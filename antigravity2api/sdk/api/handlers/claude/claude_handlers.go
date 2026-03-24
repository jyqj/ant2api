// Package claude provides HTTP handlers for Claude API endpoints.
// This package implements Anthropic's Messages API interface, supporting both
// streaming (SSE) and non-streaming responses. It reuses the shared BaseAPIHandler
// infrastructure for auth management, load balancing, and backend execution.
package claude

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	. "github.com/router-for-me/antigravity2api/internal/constant"
	"github.com/router-for-me/antigravity2api/internal/interfaces"
	"github.com/router-for-me/antigravity2api/internal/registry"
	"github.com/router-for-me/antigravity2api/sdk/api/handlers"
	"github.com/router-for-me/antigravity2api/sdk/cliproxy/auth"
	"github.com/tidwall/gjson"
)

// ClaudeAPIHandler contains the handlers for Claude Messages API endpoints.
type ClaudeAPIHandler struct {
	*handlers.BaseAPIHandler
}

// NewClaudeAPIHandler creates a new Claude API handlers instance.
func NewClaudeAPIHandler(apiHandlers *handlers.BaseAPIHandler) *ClaudeAPIHandler {
	return &ClaudeAPIHandler{
		BaseAPIHandler: apiHandlers,
	}
}

// HandlerType returns the identifier for this handler implementation.
func (h *ClaudeAPIHandler) HandlerType() string {
	return Claude
}

// Models returns the Claude-compatible model metadata supported by this handler.
func (h *ClaudeAPIHandler) Models() []map[string]any {
	modelRegistry := registry.GetGlobalRegistry()
	return modelRegistry.GetAvailableModels("claude")
}

// claudeErrorResponse represents a Claude API error response format.
type claudeErrorResponse struct {
	Type  string         `json:"type"`
	Error claudeErrBody  `json:"error"`
}

type claudeErrBody struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// writeClaudeError writes an error in Anthropic's error format.
func writeClaudeError(c *gin.Context, status int, errType, message string) {
	c.JSON(status, claudeErrorResponse{
		Type: "error",
		Error: claudeErrBody{
			Type:    errType,
			Message: message,
		},
	})
}

// writeClaudeErrorFromMsg converts an internal ErrorMessage to Claude error format.
func writeClaudeErrorFromMsg(c *gin.Context, msg *interfaces.ErrorMessage) {
	status := http.StatusInternalServerError
	if msg != nil && msg.StatusCode > 0 {
		status = msg.StatusCode
	}
	errType := "api_error"
	switch status {
	case http.StatusBadRequest:
		errType = "invalid_request_error"
	case http.StatusUnauthorized:
		errType = "authentication_error"
	case http.StatusForbidden:
		errType = "permission_error"
	case http.StatusNotFound:
		errType = "not_found_error"
	case http.StatusTooManyRequests:
		errType = "rate_limit_error"
	case http.StatusRequestEntityTooLarge:
		errType = "request_too_large"
	}
	errText := http.StatusText(status)
	if msg != nil && msg.Error != nil {
		if v := msg.Error.Error(); v != "" {
			errText = v
		}
	}
	writeClaudeError(c, status, errType, errText)
}

// Messages handles the POST /v1/messages endpoint (Anthropic Messages API).
// It supports both streaming and non-streaming responses.
func (h *ClaudeAPIHandler) Messages(c *gin.Context) {
	rawJSON, err := c.GetRawData()
	if err != nil {
		writeClaudeError(c, http.StatusBadRequest, "invalid_request_error",
			fmt.Sprintf("Invalid request body: %v", err))
		return
	}

	modelName := gjson.GetBytes(rawJSON, "model").String()
	if modelName == "" {
		writeClaudeError(c, http.StatusBadRequest, "invalid_request_error",
			"Missing required field: model")
		return
	}

	if sessionID := extractSessionID(rawJSON); sessionID != "" {
		affinityCache := auth.GetSessionAffinityCache()
		ctx := c.Request.Context()
		if pinnedAuth := affinityCache.Lookup(sessionID); pinnedAuth != "" {
			ctx = handlers.WithPinnedAuthID(ctx, pinnedAuth)
		}
		sid := sessionID
		ctx = handlers.WithSelectedAuthIDCallback(ctx, func(selectedID string) {
			affinityCache.Bind(sid, selectedID)
		})
		ctx = handlers.WithExecutionSessionID(ctx, sessionID)
		c.Request = c.Request.WithContext(ctx)
	}

	stream := gjson.GetBytes(rawJSON, "stream").Bool()

	if stream {
		h.handleStreamingMessages(c, rawJSON, modelName)
	} else {
		h.handleNonStreamingMessages(c, rawJSON, modelName)
	}
}

// extractSessionID scans the messages array for a Claude Code SDK "init"
// system message and returns its session_id value (if any).
func extractSessionID(rawJSON []byte) string {
	messages := gjson.GetBytes(rawJSON, "messages")
	if !messages.IsArray() {
		return ""
	}
	for _, msg := range messages.Array() {
		if msg.Get("type").String() != "system" {
			continue
		}
		if msg.Get("subtype").String() != "init" {
			continue
		}
		if sid := strings.TrimSpace(msg.Get("session_id").String()); sid != "" {
			return sid
		}
		if sid := strings.TrimSpace(msg.Get("sessionId").String()); sid != "" {
			return sid
		}
	}
	return ""
}

// handleNonStreamingMessages handles non-streaming Claude Messages API requests.
func (h *ClaudeAPIHandler) handleNonStreamingMessages(c *gin.Context, rawJSON []byte, modelName string) {
	c.Header("Content-Type", "application/json")

	cliCtx, cliCancel := h.GetContextWithCancel(h, c, context.Background())
	stopKeepAlive := h.StartNonStreamingKeepAlive(c, cliCtx)
	resp, upstreamHeaders, errMsg := h.ExecuteWithAuthManager(cliCtx, h.HandlerType(), modelName, rawJSON, h.GetAlt(c))
	stopKeepAlive()
	if errMsg != nil {
		writeClaudeErrorFromMsg(c, errMsg)
		cliCancel(errMsg.Error)
		return
	}
	handlers.WriteUpstreamHeaders(c.Writer.Header(), upstreamHeaders)
	_, _ = c.Writer.Write(resp)
	cliCancel()
}

// handleStreamingMessages handles streaming Claude Messages API requests.
// Claude streaming uses SSE with event types: message_start, content_block_start,
// content_block_delta, content_block_stop, message_delta, message_stop.
func (h *ClaudeAPIHandler) handleStreamingMessages(c *gin.Context, rawJSON []byte, modelName string) {
	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		writeClaudeError(c, http.StatusInternalServerError, "api_error", "Streaming not supported")
		return
	}

	cliCtx, cliCancel := h.GetContextWithCancel(h, c, context.Background())
	dataChan, upstreamHeaders, errChan := h.ExecuteStreamWithAuthManager(cliCtx, h.HandlerType(), modelName, rawJSON, h.GetAlt(c))

	setSSEHeaders := func() {
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Header("Access-Control-Allow-Origin", "*")
	}

	// Peek at the first chunk to determine success or failure before setting headers
	for {
		select {
		case <-c.Request.Context().Done():
			cliCancel(c.Request.Context().Err())
			return
		case errMsg, ok := <-errChan:
			if !ok {
				errChan = nil
				continue
			}
			writeClaudeErrorFromMsg(c, errMsg)
			if errMsg != nil {
				cliCancel(errMsg.Error)
			} else {
				cliCancel(nil)
			}
			return
		case chunk, ok := <-dataChan:
			if !ok {
				// Stream closed without data
				setSSEHeaders()
				handlers.WriteUpstreamHeaders(c.Writer.Header(), upstreamHeaders)
				flusher.Flush()
				cliCancel(nil)
				return
			}

			// Success: commit to streaming headers
			setSSEHeaders()
			handlers.WriteUpstreamHeaders(c.Writer.Header(), upstreamHeaders)

			// Claude SSE chunks come pre-formatted from the translator with event: lines
			h.writeClaudeChunk(c.Writer, flusher, chunk)

			// Forward remaining stream
			h.forwardClaudeStream(c, flusher, func(err error) { cliCancel(err) }, dataChan, errChan)
			return
		}
	}
}

// writeClaudeChunk writes a single SSE chunk.
// The translator produces raw SSE data for Claude; each chunk may contain
// multiple SSE events (each prefixed with "event:" and "data:" lines).
func (h *ClaudeAPIHandler) writeClaudeChunk(w http.ResponseWriter, flusher http.Flusher, chunk []byte) {
	_, _ = w.Write(chunk)
	_, _ = w.Write([]byte("\n\n"))
	flusher.Flush()
}

// forwardClaudeStream forwards the remaining SSE stream using the ForwardStream helper.
func (h *ClaudeAPIHandler) forwardClaudeStream(c *gin.Context, flusher http.Flusher, cancel func(error), data <-chan []byte, errs <-chan *interfaces.ErrorMessage) {
	h.ForwardStream(c, flusher, cancel, data, errs, handlers.StreamForwardOptions{
		WriteChunk: func(chunk []byte) {
			_, _ = c.Writer.Write(chunk)
			_, _ = c.Writer.Write([]byte("\n\n"))
		},
		WriteTerminalError: func(errMsg *interfaces.ErrorMessage) {
			if errMsg == nil {
				return
			}
			status := http.StatusInternalServerError
			if errMsg.StatusCode > 0 {
				status = errMsg.StatusCode
			}
			errType := "api_error"
			errText := http.StatusText(status)
			if errMsg.Error != nil && errMsg.Error.Error() != "" {
				errText = errMsg.Error.Error()
			}
			errPayload, _ := json.Marshal(claudeErrorResponse{
				Type: "error",
				Error: claudeErrBody{
					Type:    errType,
					Message: errText,
				},
			})
			_, _ = fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", string(errPayload))
		},
		WriteDone: nil, // Claude streaming ends naturally with message_stop event from the translator
	})
}
