// Package claude provides response translation functionality for Claude Code API compatibility.
// This package handles the conversion of backend client responses into Claude Code-compatible
// Server-Sent Events (SSE) format, implementing a sophisticated state machine that manages
// different response types including text content, thinking processes, and function calls.
// The translation ensures proper sequencing of SSE events and maintains state across
// multiple response chunks to provide a seamless streaming experience.
package claude

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"github.com/router-for-me/antigravity2api/internal/cache"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// Params holds parameters for response conversion and maintains state across streaming chunks.
// This structure tracks the current state of the response translation process to ensure
// proper sequencing of SSE events and transitions between different content types.
type Params struct {
	HasFirstResponse     bool   // Indicates if the initial message_start event has been sent
	ResponseType         int    // Current response type: 0=none, 1=content, 2=thinking, 3=function
	ResponseIndex        int    // Index counter for content blocks in the streaming response
	HasFinishReason      bool   // Tracks whether a finish reason has been observed
	FinishReason         string // The finish reason string returned by the provider
	HasUsageMetadata     bool   // Tracks whether usage metadata has been observed
	PromptTokenCount     int64  // input_tokens (uncached portion)
	CandidatesTokenCount int64  // Cached candidate token count from usage metadata
	ThoughtsTokenCount   int64  // Cached thinking token count from usage metadata
	TotalTokenCount      int64  // Cached total token count from usage metadata
	CachedTokenCount     int64  // cache_read_input_tokens
	CacheCreationCount   int64  // cache_creation_input_tokens
	RawPromptTokenCount  int64  // raw promptTokenCount from backend (before split)
	HasSentFinalEvents   bool   // Indicates if final content/message events have been sent
	HasToolUse           bool   // Indicates if tool use was observed in the stream
	HasContent           bool   // Tracks whether any content (text, thinking, or tool use) has been output

	// Signature caching support
	CurrentThinkingText strings.Builder // Accumulates thinking text for signature caching

	GroundingEmitted bool // Whether grounding citations have already been streamed

	// Compaction mode: when alt=responses/compact, text blocks become compaction blocks.
	IsCompactResponse bool

	// Server-side tool tracking (Anthropic server_tool_use protocol)
	ServerToolsDetected      bool   // Whether original request contained server-side tool declarations
	HasWebSearchTool         bool   // web_search_* tool in original request
	HasWebFetchTool          bool   // web_fetch_* tool in original request
	HasCodeExecTool          bool   // code_execution_* tool in original request
	UseCodeExecution20250825 bool   // Whether the request opted into code-execution-2025-08-25 semantics
	LastCodeExecToolUseID    string // Tracks the latest emitted code execution server_tool_use id
	WebSearchRequests        int    // Counter of web search server_tool_use blocks emitted
	WebFetchRequests         int    // Counter of web fetch server_tool_use blocks emitted
}

// toolUseIDCounter provides a process-wide unique counter for tool use identifiers.
var toolUseIDCounter uint64

func nextClaudeToolUseID(name, explicitID string) string {
	if explicitID != "" {
		return explicitID
	}
	if name == "" {
		name = "tool"
	}
	return fmt.Sprintf("%s-%d-%d", name, time.Now().UnixNano(), atomic.AddUint64(&toolUseIDCounter, 1))
}

func nextServerToolUseID() string {
	return fmt.Sprintf("srvtoolu_%d_%d", time.Now().UnixNano(), atomic.AddUint64(&toolUseIDCounter, 1))
}

func compactBlockStart(params *Params) string {
	if params.IsCompactResponse {
		return fmt.Sprintf(`{"type":"content_block_start","index":%d,"content_block":{"type":"compaction"}}`, params.ResponseIndex)
	}
	return fmt.Sprintf(`{"type":"content_block_start","index":%d,"content_block":{"type":"text","text":""}}`, params.ResponseIndex)
}

func compactDelta(params *Params, text string) string {
	if params.IsCompactResponse {
		data, _ := sjson.Set(
			fmt.Sprintf(`{"type":"content_block_delta","index":%d,"delta":{"type":"compaction_delta","content":""}}`, params.ResponseIndex),
			"delta.content", text)
		return data
	}
	data, _ := sjson.Set(
		fmt.Sprintf(`{"type":"content_block_delta","index":%d,"delta":{"type":"text_delta","text":""}}`, params.ResponseIndex),
		"delta.text", text)
	return data
}

func detectServerTools(ctx context.Context, originalRequestRawJSON []byte, params *Params) {
	if params.ServerToolsDetected || len(originalRequestRawJSON) == 0 {
		return
	}
	params.ServerToolsDetected = true
	tools := gjson.GetBytes(originalRequestRawJSON, "tools")
	if tools.IsArray() {
		for _, tool := range tools.Array() {
			toolType := tool.Get("type").String()
			if strings.HasPrefix(toolType, "web_search_") {
				params.HasWebSearchTool = true
			} else if strings.HasPrefix(toolType, "web_fetch_") {
				params.HasWebFetchTool = true
			} else if strings.HasPrefix(toolType, "code_execution_") {
				params.HasCodeExecTool = true
				if toolType == "code_execution_20250825" {
					params.UseCodeExecution20250825 = true
				}
			}
		}
	}
	if params.HasCodeExecTool && anthropicBetaEnabled(ctx, "code-execution-2025-08-25") {
		params.UseCodeExecution20250825 = true
	}
}

func anthropicBetaEnabled(ctx context.Context, want string) bool {
	if ctx == nil {
		return false
	}
	raw, _ := ctx.Value("anthropic-beta").(string)
	if raw == "" {
		return false
	}
	want = strings.ToLower(strings.TrimSpace(want))
	for _, part := range strings.Split(raw, ",") {
		if strings.ToLower(strings.TrimSpace(part)) == want {
			return true
		}
	}
	return false
}

// ConvertAntigravityResponseToClaude performs sophisticated streaming response format conversion.
// This function implements a complex state machine that translates backend client responses
// into Claude Code-compatible Server-Sent Events (SSE) format. It manages different response types
// and handles state transitions between content blocks, thinking processes, and function calls.
//
// Response type states: 0=none, 1=content, 2=thinking, 3=function
// The function maintains state across multiple calls to ensure proper SSE event sequencing.
//
// Parameters:
//   - ctx: The context for the request, used for cancellation and timeout handling
//   - modelName: The name of the model being used for the response (unused in current implementation)
//   - rawJSON: The raw JSON response from the Gemini CLI API
//   - param: A pointer to a parameter object for maintaining state between calls
//
// Returns:
//   - []string: A slice of strings, each containing a Claude Code-compatible JSON response
func ConvertAntigravityResponseToClaude(ctx context.Context, _ string, originalRequestRawJSON, requestRawJSON, rawJSON []byte, param *any) []string {
	if *param == nil {
		*param = &Params{
			HasFirstResponse: false,
			ResponseType:     0,
			ResponseIndex:    0,
		}
	}
	modelName := gjson.GetBytes(requestRawJSON, "model").String()

	params := (*param).(*Params)
	detectServerTools(ctx, originalRequestRawJSON, params)
	if !params.IsCompactResponse {
		if alt, _ := ctx.Value("alt").(string); alt == "responses/compact" {
			params.IsCompactResponse = true
		}
	}

	if bytes.Equal(rawJSON, []byte("[DONE]")) {
		output := ""
		// Only send final events if we have actually output content
		if params.HasContent {
			appendFinalEvents(params, &output, true)
			return []string{
				output + "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n\n",
			}
		}
		return []string{}
	}

	output := ""

	// Initialize the streaming session with a message_start event
	// This is only sent for the very first response chunk to establish the streaming session
	if !params.HasFirstResponse {
		output = "event: message_start\n"

		// Create the initial message structure with default values according to Claude Code API specification
		// This follows the Claude Code API specification for streaming message initialization
		messageStartTemplate := `{"type": "message_start", "message": {"id": "msg_1nZdL29xx5MUA1yADyHTEsnR8uuvGzszyY", "type": "message", "role": "assistant", "content": [], "model": "claude-3-5-sonnet-20241022", "stop_reason": null, "stop_sequence": null, "usage": {"input_tokens": 0, "output_tokens": 0}}}`

		// Use cpaUsageMetadata within the message_start event for Claude.
		rawPrompt := gjson.GetBytes(rawJSON, "response.cpaUsageMetadata.promptTokenCount").Int()
		cached := gjson.GetBytes(rawJSON, "response.cpaUsageMetadata.cachedContentTokenCount").Int()
		tailTokens := estimateUncachedTailTokens(requestRawJSON, rawPrompt)
		var inputTokens, cacheCreation, cacheRead int64
		splitCacheUsage(rawPrompt, cached, &inputTokens, &cacheCreation, &cacheRead, tailTokens)
		messageStartTemplate, _ = sjson.Set(messageStartTemplate, "message.usage.input_tokens", inputTokens)
		if candidatesTokenCount := gjson.GetBytes(rawJSON, "response.cpaUsageMetadata.candidatesTokenCount"); candidatesTokenCount.Exists() {
			messageStartTemplate, _ = sjson.Set(messageStartTemplate, "message.usage.output_tokens", candidatesTokenCount.Int())
		}
		messageStartTemplate, _ = sjson.Set(messageStartTemplate, "message.usage.cache_creation_input_tokens", cacheCreation)
		messageStartTemplate, _ = sjson.Set(messageStartTemplate, "message.usage.cache_read_input_tokens", cacheRead)

		// Override default values with actual response metadata if available from the Gemini CLI response
		if modelVersionResult := gjson.GetBytes(rawJSON, "response.modelVersion"); modelVersionResult.Exists() {
			messageStartTemplate, _ = sjson.Set(messageStartTemplate, "message.model", modelVersionResult.String())
		}
		if responseIDResult := gjson.GetBytes(rawJSON, "response.responseId"); responseIDResult.Exists() {
			messageStartTemplate, _ = sjson.Set(messageStartTemplate, "message.id", responseIDResult.String())
		}
		output = output + fmt.Sprintf("data: %s\n\n\n", messageStartTemplate)

		params.HasFirstResponse = true
	}

	// Process the response parts array from the backend client
	// Each part can contain text content, thinking content, or function calls
	partsResult := gjson.GetBytes(rawJSON, "response.candidates.0.content.parts")
	if partsResult.IsArray() {
		partResults := partsResult.Array()
		for i := 0; i < len(partResults); i++ {
			partResult := partResults[i]

			// Extract the different types of content from each part
			partTextResult := partResult.Get("text")
			functionCallResult := partResult.Get("functionCall")

			// Handle text content (both regular content and thinking)
			if partTextResult.Exists() {
			// Process thinking content (internal reasoning)
			if partResult.Get("thought").Bool() {
				if params.IsCompactResponse {
					if sig := partResult.Get("thoughtSignature"); sig.Exists() && sig.String() != "" {
						if params.CurrentThinkingText.Len() > 0 {
							cache.CacheSignature(modelName, params.CurrentThinkingText.String(), sig.String())
							params.CurrentThinkingText.Reset()
						}
					} else {
						params.CurrentThinkingText.WriteString(partTextResult.String())
					}
				} else if thoughtSignature := partResult.Get("thoughtSignature"); thoughtSignature.Exists() && thoughtSignature.String() != "" {
						if params.CurrentThinkingText.Len() > 0 {
							cache.CacheSignature(modelName, params.CurrentThinkingText.String(), thoughtSignature.String())
							params.CurrentThinkingText.Reset()
						}

						output = output + "event: content_block_delta\n"
						data, _ := sjson.Set(fmt.Sprintf(`{"type":"content_block_delta","index":%d,"delta":{"type":"signature_delta","signature":""}}`, params.ResponseIndex), "delta.signature", fmt.Sprintf("%s#%s", cache.GetModelGroup(modelName), thoughtSignature.String()))
						output = output + fmt.Sprintf("data: %s\n\n\n", data)
						params.HasContent = true
					} else if params.ResponseType == 2 {
						params.CurrentThinkingText.WriteString(partTextResult.String())
						output = output + "event: content_block_delta\n"
						data, _ := sjson.Set(fmt.Sprintf(`{"type":"content_block_delta","index":%d,"delta":{"type":"thinking_delta","thinking":""}}`, params.ResponseIndex), "delta.thinking", partTextResult.String())
						output = output + fmt.Sprintf("data: %s\n\n\n", data)
						params.HasContent = true
					} else {
						if params.ResponseType != 0 {
							output = output + "event: content_block_stop\n"
							output = output + fmt.Sprintf(`data: {"type":"content_block_stop","index":%d}`, params.ResponseIndex)
							output = output + "\n\n\n"
							params.ResponseIndex++
						}

						output = output + "event: content_block_start\n"
						output = output + fmt.Sprintf(`data: {"type":"content_block_start","index":%d,"content_block":{"type":"thinking","thinking":""}}`, params.ResponseIndex)
						output = output + "\n\n\n"
						output = output + "event: content_block_delta\n"
						data, _ := sjson.Set(fmt.Sprintf(`{"type":"content_block_delta","index":%d,"delta":{"type":"thinking_delta","thinking":""}}`, params.ResponseIndex), "delta.thinking", partTextResult.String())
						output = output + fmt.Sprintf("data: %s\n\n\n", data)
						params.ResponseType = 2
						params.HasContent = true
						params.CurrentThinkingText.Reset()
						params.CurrentThinkingText.WriteString(partTextResult.String())
					}
				} else {
					finishReasonResult := gjson.GetBytes(rawJSON, "response.candidates.0.finishReason")
					if partTextResult.String() != "" || !finishReasonResult.Exists() {
						if params.ResponseType == 1 {
							output = output + "event: content_block_delta\n"
							output = output + fmt.Sprintf("data: %s\n\n\n", compactDelta(params, partTextResult.String()))
							params.HasContent = true
						} else {
							if params.ResponseType != 0 {
								output = output + "event: content_block_stop\n"
								output = output + fmt.Sprintf(`data: {"type":"content_block_stop","index":%d}`, params.ResponseIndex)
								output = output + "\n\n\n"
								params.ResponseIndex++
							}
							if partTextResult.String() != "" {
								output = output + "event: content_block_start\n"
								output = output + fmt.Sprintf("data: %s", compactBlockStart(params))
								output = output + "\n\n\n"
								output = output + "event: content_block_delta\n"
								output = output + fmt.Sprintf("data: %s\n\n\n", compactDelta(params, partTextResult.String()))
								params.ResponseType = 1
								params.HasContent = true
							}
						}
					}
				}
			} else if functionCallResult.Exists() {
				// Handle function/tool calls from the AI model
				params.HasToolUse = true
				fcName := functionCallResult.Get("name").String()

				// Handle state transitions when switching to function calls
				if params.ResponseType == 3 {
					output = output + "event: content_block_stop\n"
					output = output + fmt.Sprintf(`data: {"type":"content_block_stop","index":%d}`, params.ResponseIndex)
					output = output + "\n\n\n"
					params.ResponseIndex++
					params.ResponseType = 0
				}

				if params.ResponseType != 0 {
					output = output + "event: content_block_stop\n"
					output = output + fmt.Sprintf(`data: {"type":"content_block_stop","index":%d}`, params.ResponseIndex)
					output = output + "\n\n\n"
					params.ResponseIndex++
				}

				output = output + "event: content_block_start\n"

				data := fmt.Sprintf(`{"type":"content_block_start","index":%d,"content_block":{"type":"tool_use","id":"","name":"","input":{}}}`, params.ResponseIndex)
				data, _ = sjson.Set(data, "content_block.id", nextClaudeToolUseID(fcName, functionCallResult.Get("id").String()))
				data, _ = sjson.Set(data, "content_block.name", fcName)
				output = output + fmt.Sprintf("data: %s\n\n\n", data)

				if fcArgsResult := functionCallResult.Get("args"); fcArgsResult.Exists() {
					output = output + "event: content_block_delta\n"
					data, _ = sjson.Set(fmt.Sprintf(`{"type":"content_block_delta","index":%d,"delta":{"type":"input_json_delta","partial_json":""}}`, params.ResponseIndex), "delta.partial_json", fcArgsResult.Raw)
					output = output + fmt.Sprintf("data: %s\n\n\n", data)
				}
				params.ResponseType = 3
				params.HasContent = true
			} else if execCode := partResult.Get("executableCode"); execCode.Exists() && params.HasCodeExecTool {
				output += emitCloseCurrentBlock(params)
				output += emitCodeExecutionToolUseBlock(params, execCode)
			} else if execResult := partResult.Get("codeExecutionResult"); execResult.Exists() && params.HasCodeExecTool {
				output += emitCloseCurrentBlock(params)
				output += emitCodeExecutionResult(params, execResult)
			}
		}
	}

	if finishReasonResult := gjson.GetBytes(rawJSON, "response.candidates.0.finishReason"); finishReasonResult.Exists() {
		params.HasFinishReason = true
		params.FinishReason = finishReasonResult.String()
	}

	if usageResult := gjson.GetBytes(rawJSON, "response.usageMetadata"); usageResult.Exists() {
		params.HasUsageMetadata = true
		rawPrompt := usageResult.Get("promptTokenCount").Int()
		cached := usageResult.Get("cachedContentTokenCount").Int()
		params.RawPromptTokenCount = rawPrompt
		tailTokens := estimateUncachedTailTokens(requestRawJSON, rawPrompt)
		splitCacheUsage(rawPrompt, cached,
			&params.PromptTokenCount, &params.CacheCreationCount, &params.CachedTokenCount, tailTokens)
		params.CandidatesTokenCount = usageResult.Get("candidatesTokenCount").Int()
		params.ThoughtsTokenCount = usageResult.Get("thoughtsTokenCount").Int()
		params.TotalTokenCount = usageResult.Get("totalTokenCount").Int()
		if params.CandidatesTokenCount == 0 && params.TotalTokenCount > 0 {
			params.CandidatesTokenCount = params.TotalTokenCount - params.RawPromptTokenCount
			if params.CandidatesTokenCount < 0 {
				params.CandidatesTokenCount = 0
			}
		}
	}

	if params.HasFinishReason && !params.GroundingEmitted {
		grounding := gjson.GetBytes(rawJSON, "response.candidates.0.groundingMetadata")
		if grounding.Exists() {
			params.GroundingEmitted = true
			emittedGrounding := false
			if params.HasWebSearchTool {
				if toolOutput := emitStreamingServerToolUseFromGrounding(grounding, params); toolOutput != "" {
					output += toolOutput
					emittedGrounding = true
				}
			}
			if params.HasWebFetchTool {
				if toolOutput := emitStreamingWebFetchToolUseFromGrounding(grounding, params); toolOutput != "" {
					output += toolOutput
					emittedGrounding = true
				}
			}
			if !emittedGrounding {
				output += emitStreamingGroundingCitations(grounding, params)
			}
		}
	}

	if params.HasUsageMetadata && params.HasFinishReason {
		appendFinalEvents(params, &output, false)
	}

	return []string{output}
}

func emitStreamingGroundingCitations(grounding gjson.Result, params *Params) string {
	chunks := grounding.Get("groundingChunks")
	if !chunks.IsArray() || chunks.Get("#").Int() == 0 {
		return ""
	}
	type sourceEntry struct {
		URL   string
		Title string
	}
	sources := make([]sourceEntry, 0, int(chunks.Get("#").Int()))
	for _, chunk := range chunks.Array() {
		web := chunk.Get("web")
		if !web.Exists() {
			web = chunk.Get("retrievedContext")
		}
		sources = append(sources, sourceEntry{
			URL:   web.Get("uri").String(),
			Title: web.Get("title").String(),
		})
	}
	if len(sources) == 0 {
		return ""
	}

	out := ""
	supports := grounding.Get("groundingSupports")

	closePreviousBlock := func() {
		if params.ResponseType != 0 {
			stopEvent := fmt.Sprintf(`{"type":"content_block_stop","index":%d}`, params.ResponseIndex)
			out += fmt.Sprintf("event: content_block_stop\ndata: %s\n\n\n", stopEvent)
			params.ResponseIndex++
		}
	}

	buildCitationsJSON := func(cited []sourceEntry, citedText string) string {
		arr := `[]`
		for _, src := range cited {
			cite := `{"type":"web_search_result"}`
			cite, _ = sjson.Set(cite, "url", src.URL)
			cite, _ = sjson.Set(cite, "title", src.Title)
			if citedText != "" {
				cite, _ = sjson.Set(cite, "cited_text", citedText)
			}
			arr, _ = sjson.SetRaw(arr, "-1", cite)
		}
		return arr
	}

	emitCitationBlock := func(text string, cited []sourceEntry) {
		closePreviousBlock()
		params.ResponseType = 1

		contentBlock := `{"type":"text","text":"","citations":[]}`
		contentBlock, _ = sjson.Set(contentBlock, "text", "")
		contentBlock, _ = sjson.SetRaw(contentBlock, "citations", buildCitationsJSON(cited, text))

		startEvent := fmt.Sprintf(`{"type":"content_block_start","index":%d,"content_block":%s}`, params.ResponseIndex, contentBlock)
		out += fmt.Sprintf("event: content_block_start\ndata: %s\n\n\n", startEvent)

		delta := fmt.Sprintf(`{"type":"content_block_delta","index":%d,"delta":{"type":"text_delta","text":""}}`, params.ResponseIndex)
		delta, _ = sjson.Set(delta, "delta.text", text)
		out += fmt.Sprintf("event: content_block_delta\ndata: %s\n\n\n", delta)

		params.HasContent = true
	}

	if supports.IsArray() && supports.Get("#").Int() > 0 {
		for _, support := range supports.Array() {
			text := support.Get("segment.text").String()
			if text == "" {
				continue
			}
			indices := support.Get("groundingChunkIndices")
			if !indices.IsArray() {
				continue
			}
			cited := make([]sourceEntry, 0)
			for _, idxR := range indices.Array() {
				idx := int(idxR.Int())
				if idx >= 0 && idx < len(sources) {
					cited = append(cited, sources[idx])
				}
			}
			if len(cited) > 0 {
				emitCitationBlock(text, cited)
			}
		}
	} else {
		emitCitationBlock("Sources referenced in this response.", sources)
	}
	return out
}

func appendFinalEvents(params *Params, output *string, force bool) {
	if params.HasSentFinalEvents {
		return
	}

	if !params.HasUsageMetadata && !force {
		return
	}

	// Only send final events if we have actually output content
	if !params.HasContent {
		return
	}

	if params.ResponseType != 0 {
		*output = *output + "event: content_block_stop\n"
		*output = *output + fmt.Sprintf(`data: {"type":"content_block_stop","index":%d}`, params.ResponseIndex)
		*output = *output + "\n\n\n"
		params.ResponseType = 0
	}

	stopReason := resolveStopReason(params)
	if params.IsCompactResponse {
		stopReason = "compaction"
	}
	usageOutputTokens := params.CandidatesTokenCount + params.ThoughtsTokenCount
	if usageOutputTokens == 0 && params.TotalTokenCount > 0 {
		usageOutputTokens = params.TotalTokenCount - params.RawPromptTokenCount
		if usageOutputTokens < 0 {
			usageOutputTokens = 0
		}
	}

	*output = *output + "event: message_delta\n"
	*output = *output + "data: "
	delta := fmt.Sprintf(`{"type":"message_delta","delta":{"stop_reason":"%s","stop_sequence":null},"usage":{"input_tokens":%d,"output_tokens":%d,"cache_creation_input_tokens":%d,"cache_read_input_tokens":%d}}`,
		stopReason, params.PromptTokenCount, usageOutputTokens, params.CacheCreationCount, params.CachedTokenCount)
	if params.WebSearchRequests > 0 {
		delta, _ = sjson.Set(delta, "usage.server_tool_use.web_search_requests", params.WebSearchRequests)
	}
	if params.WebFetchRequests > 0 {
		delta, _ = sjson.Set(delta, "usage.server_tool_use.web_fetch_requests", params.WebFetchRequests)
	}
	*output = *output + delta + "\n\n\n"

	params.HasSentFinalEvents = true
}

// estimateUncachedTailTokens computes the approximate number of prompt tokens
// that fall AFTER the last cache breakpoint in the translated Antigravity payload.
// It uses a proportional byte-ratio approach: tailTokens ≈ rawPrompt × tailBytes / totalBytes.
// This is more accurate than a fixed bytes-per-token heuristic because it self-calibrates
// against the backend's actual rawPrompt count regardless of which tokenizer produced it.
func estimateUncachedTailTokens(translatedPayload []byte, rawPrompt int64) int64 {
	if rawPrompt <= 0 || len(translatedPayload) == 0 {
		return 0
	}

	contents := gjson.GetBytes(translatedPayload, "request.contents")
	if !contents.IsArray() {
		return 0
	}

	contentArr := contents.Array()
	lastBP := int64(-1)
	for i, content := range contentArr {
		role := content.Get("role").String()
		if (role == "user" || role == "model") && i > 0 && role == "user" {
			lastBP = int64(i - 1)
		}
	}
	if lastBP < 0 {
		return 0
	}

	var totalBytes, tailBytes int64
	for i, content := range contentArr {
		size := int64(len(content.Raw))
		totalBytes += size
		if int64(i) > lastBP {
			tailBytes += size
		}
	}

	if sys := gjson.GetBytes(translatedPayload, "request.systemInstruction"); sys.Exists() {
		totalBytes += int64(len(sys.Raw))
	}
	if tools := gjson.GetBytes(translatedPayload, "request.tools"); tools.Exists() {
		totalBytes += int64(len(tools.Raw))
	}

	if totalBytes == 0 || tailBytes == 0 {
		return 0
	}

	estimated := rawPrompt * tailBytes / totalBytes
	if estimated >= rawPrompt {
		estimated = rawPrompt - 1
	}
	if estimated < 0 {
		estimated = 0
	}
	return estimated
}

// splitCacheUsage maps the backend's (promptTokenCount, cachedContentTokenCount) to
// Claude-compatible (input_tokens, cache_creation_input_tokens, cache_read_input_tokens).
//
// Cache HIT  (cached > 0): read = cached,  creation = 0,          input = raw - cached
// Cache MISS (cached == 0): read = 0,       creation = raw - tail, input = tail
//
// The uncachedTail parameter (from estimateUncachedTailTokens) allows the MISS case to
// correctly attribute tokens after the last cache breakpoint as input_tokens rather than
// lumping everything into cache_creation_input_tokens.
func splitCacheUsage(rawPrompt, cached int64, inputTokens, cacheCreation, cacheRead *int64, uncachedTail int64) {
	if cached > 0 {
		*cacheRead = cached
		*cacheCreation = 0
		*inputTokens = rawPrompt - cached
		if *inputTokens < 0 {
			*inputTokens = 0
		}
	} else if rawPrompt > 0 {
		*cacheRead = 0
		if uncachedTail > 0 && uncachedTail < rawPrompt {
			*cacheCreation = rawPrompt - uncachedTail
			*inputTokens = uncachedTail
		} else {
			*cacheCreation = rawPrompt
			*inputTokens = 0
		}
	}
}

func resolveStopReason(params *Params) string {
	return mapFinishReasonToStopReason(params.FinishReason, params.HasToolUse)
}

func mapFinishReasonToStopReason(finishReason string, hasToolUse bool) string {
	if hasToolUse {
		return "tool_use"
	}

	switch strings.ToUpper(strings.TrimSpace(finishReason)) {
	case "MAX_TOKENS":
		return "max_tokens"
	case "PAUSE", "PAUSE_TURN", "STOP_REASON_PAUSE_TURN", "FINISH_REASON_PAUSE_TURN":
		return "pause_turn"
	case "STOP", "FINISH_REASON_UNSPECIFIED", "UNKNOWN", "":
		return "end_turn"
	default:
		if strings.Contains(strings.ToUpper(finishReason), "PAUSE") {
			return "pause_turn"
		}
		return "end_turn"
	}
}

// ConvertAntigravityResponseToClaudeNonStream converts a non-streaming Gemini CLI response to a non-streaming Claude response.
//
// Parameters:
//   - ctx: The context for the request.
//   - modelName: The name of the model.
//   - rawJSON: The raw JSON response from the Gemini CLI API.
//   - param: A pointer to a parameter object for the conversion.
//
// Returns:
//   - string: A Claude-compatible JSON response.
func ConvertAntigravityResponseToClaudeNonStream(ctx context.Context, _ string, originalRequestRawJSON, requestRawJSON, rawJSON []byte, _ *any) string {
	modelName := gjson.GetBytes(requestRawJSON, "model").String()

	var nsParams Params
	detectServerTools(ctx, originalRequestRawJSON, &nsParams)
	if alt, _ := ctx.Value("alt").(string); alt == "responses/compact" {
		nsParams.IsCompactResponse = true
	}

	root := gjson.ParseBytes(rawJSON)
	rawPromptTokens := root.Get("response.usageMetadata.promptTokenCount").Int()
	candidateTokens := root.Get("response.usageMetadata.candidatesTokenCount").Int()
	thoughtTokens := root.Get("response.usageMetadata.thoughtsTokenCount").Int()
	totalTokens := root.Get("response.usageMetadata.totalTokenCount").Int()
	cachedBackend := root.Get("response.usageMetadata.cachedContentTokenCount").Int()
	outputTokens := candidateTokens + thoughtTokens
	if outputTokens == 0 && totalTokens > 0 {
		outputTokens = totalTokens - rawPromptTokens
		if outputTokens < 0 {
			outputTokens = 0
		}
	}

	tailTokens := estimateUncachedTailTokens(requestRawJSON, rawPromptTokens)
	var inputTokens, cacheCreation, cacheRead int64
	splitCacheUsage(rawPromptTokens, cachedBackend, &inputTokens, &cacheCreation, &cacheRead, tailTokens)

	responseJSON := `{"id":"","type":"message","role":"assistant","model":"","content":null,"stop_reason":null,"stop_sequence":null,"usage":{"input_tokens":0,"output_tokens":0,"cache_creation_input_tokens":0,"cache_read_input_tokens":0}}`
	responseJSON, _ = sjson.Set(responseJSON, "id", root.Get("response.responseId").String())
	responseJSON, _ = sjson.Set(responseJSON, "model", root.Get("response.modelVersion").String())
	responseJSON, _ = sjson.Set(responseJSON, "usage.input_tokens", inputTokens)
	responseJSON, _ = sjson.Set(responseJSON, "usage.output_tokens", outputTokens)
	responseJSON, _ = sjson.Set(responseJSON, "usage.cache_creation_input_tokens", cacheCreation)
	responseJSON, _ = sjson.Set(responseJSON, "usage.cache_read_input_tokens", cacheRead)

	contentArrayInitialized := false
	ensureContentArray := func() {
		if contentArrayInitialized {
			return
		}
		responseJSON, _ = sjson.SetRaw(responseJSON, "content", "[]")
		contentArrayInitialized = true
	}

	parts := root.Get("response.candidates.0.content.parts")
	textBuilder := strings.Builder{}
	thinkingBuilder := strings.Builder{}
	thinkingSignature := ""
	hasToolCall := false
	webSearchCount := 0
	webFetchCount := 0
	lastCodeExecToolUseID := ""

	flushText := func() {
		if textBuilder.Len() == 0 {
			return
		}
		ensureContentArray()
		if nsParams.IsCompactResponse {
			block := `{"type":"compaction","content":""}`
			block, _ = sjson.Set(block, "content", textBuilder.String())
			responseJSON, _ = sjson.SetRaw(responseJSON, "content.-1", block)
		} else {
			block := `{"type":"text","text":""}`
			block, _ = sjson.Set(block, "text", textBuilder.String())
			responseJSON, _ = sjson.SetRaw(responseJSON, "content.-1", block)
		}
		textBuilder.Reset()
	}

	flushThinking := func() {
		if thinkingBuilder.Len() == 0 && thinkingSignature == "" {
			return
		}
		if nsParams.IsCompactResponse {
			thinkingBuilder.Reset()
			thinkingSignature = ""
			return
		}
		ensureContentArray()
		block := `{"type":"thinking","thinking":""}`
		block, _ = sjson.Set(block, "thinking", thinkingBuilder.String())
		if thinkingSignature != "" {
			block, _ = sjson.Set(block, "signature", fmt.Sprintf("%s#%s", cache.GetModelGroup(modelName), thinkingSignature))
		}
		responseJSON, _ = sjson.SetRaw(responseJSON, "content.-1", block)
		thinkingBuilder.Reset()
		thinkingSignature = ""
	}

	if parts.IsArray() {
		for _, part := range parts.Array() {
			isThought := part.Get("thought").Bool()
			if isThought {
				sig := part.Get("thoughtSignature")
				if !sig.Exists() {
					sig = part.Get("thought_signature")
				}
				if sig.Exists() && sig.String() != "" {
					thinkingSignature = sig.String()
				}
			}

			if text := part.Get("text"); text.Exists() && text.String() != "" {
				if isThought {
					flushText()
					thinkingBuilder.WriteString(text.String())
					continue
				}
				flushThinking()
				textBuilder.WriteString(text.String())
				continue
			}

			if functionCall := part.Get("functionCall"); functionCall.Exists() {
				flushThinking()
				flushText()
				hasToolCall = true

				name := functionCall.Get("name").String()
				toolBlock := `{"type":"tool_use","id":"","name":"","input":{}}`
				toolBlock, _ = sjson.Set(toolBlock, "id", nextClaudeToolUseID(name, functionCall.Get("id").String()))
				toolBlock, _ = sjson.Set(toolBlock, "name", name)

				if args := functionCall.Get("args"); args.Exists() && args.Raw != "" && gjson.Valid(args.Raw) && args.IsObject() {
					toolBlock, _ = sjson.SetRaw(toolBlock, "input", args.Raw)
				}

				ensureContentArray()
				responseJSON, _ = sjson.SetRaw(responseJSON, "content.-1", toolBlock)
				continue
			}

			// executableCode → server_tool_use (code_execution)
			if execCode := part.Get("executableCode"); execCode.Exists() && nsParams.HasCodeExecTool {
				flushThinking()
				flushText()
				ensureContentArray()
				srvID := nextServerToolUseID()
				lastCodeExecToolUseID = srvID
				srvBlock := `{"type":"server_tool_use","id":"","name":"code_execution","input":{}}`
				srvBlock, _ = sjson.Set(srvBlock, "id", srvID)
				inputJSON := `{}`
				inputJSON, _ = sjson.Set(inputJSON, "code", execCode.Get("code").String())
				if lang := execCode.Get("language").String(); lang != "" {
					inputJSON, _ = sjson.Set(inputJSON, "language", strings.ToLower(lang))
				}
				srvBlock, _ = sjson.SetRaw(srvBlock, "input", inputJSON)
				responseJSON, _ = sjson.SetRaw(responseJSON, "content.-1", srvBlock)
				continue
			}

			// codeExecutionResult → code_execution_tool_result
			if execResult := part.Get("codeExecutionResult"); execResult.Exists() && nsParams.HasCodeExecTool {
				flushThinking()
				flushText()
				ensureContentArray()
				resultBlock := buildCodeExecutionResultBlock(execResult, lastCodeExecToolUseID, nsParams.UseCodeExecution20250825)
				responseJSON, _ = sjson.SetRaw(responseJSON, "content.-1", resultBlock)
				continue
			}
		}
	}

	flushThinking()
	flushText()

	// Grounding → server_tool_use or legacy citations
	emittedGrounding := false
	if nsParams.HasWebSearchTool {
		if count := appendServerToolUseFromGrounding(root, ensureContentArray, &responseJSON); count > 0 {
			webSearchCount += count
			emittedGrounding = true
		}
	}
	if nsParams.HasWebFetchTool {
		if count := appendWebFetchToolUseFromGrounding(root, ensureContentArray, &responseJSON); count > 0 {
			webFetchCount += count
			emittedGrounding = true
		}
	}
	if !emittedGrounding {
		appendGroundingCitations(root, ensureContentArray, &responseJSON)
	}

	stopReason := mapFinishReasonToStopReason(root.Get("response.candidates.0.finishReason").String(), hasToolCall)
	if nsParams.IsCompactResponse {
		stopReason = "compaction"
	}
	responseJSON, _ = sjson.Set(responseJSON, "stop_reason", stopReason)

	if webSearchCount > 0 {
		responseJSON, _ = sjson.Set(responseJSON, "usage.server_tool_use.web_search_requests", webSearchCount)
	}
	if webFetchCount > 0 {
		responseJSON, _ = sjson.Set(responseJSON, "usage.server_tool_use.web_fetch_requests", webFetchCount)
	}

	if rawPromptTokens == 0 && outputTokens == 0 {
		if usageMeta := root.Get("response.usageMetadata"); !usageMeta.Exists() {
			responseJSON, _ = sjson.Delete(responseJSON, "usage")
		}
	}

	return responseJSON
}

type groundingSource struct {
	URL      string
	Title    string
	PageAge  string
	Content  string
	IsWebCtx bool
}

func collectGroundingSources(grounding gjson.Result) []groundingSource {
	chunks := grounding.Get("groundingChunks")
	if !chunks.IsArray() || chunks.Get("#").Int() == 0 {
		return nil
	}

	supportTexts := make(map[int][]string)
	if supports := grounding.Get("groundingSupports"); supports.IsArray() {
		for _, support := range supports.Array() {
			text := strings.TrimSpace(support.Get("segment.text").String())
			if text == "" {
				continue
			}
			indices := support.Get("groundingChunkIndices")
			if !indices.IsArray() {
				continue
			}
			for _, idxR := range indices.Array() {
				idx := int(idxR.Int())
				if idx < 0 {
					continue
				}
				supportTexts[idx] = appendUniqueString(supportTexts[idx], text)
			}
		}
	}

	sources := make([]groundingSource, 0, int(chunks.Get("#").Int()))
	for idx, chunk := range chunks.Array() {
		web := chunk.Get("web")
		isCtx := false
		if !web.Exists() {
			web = chunk.Get("retrievedContext")
			isCtx = true
		}
		sources = append(sources, groundingSource{
			URL:      web.Get("uri").String(),
			Title:    web.Get("title").String(),
			PageAge:  web.Get("pageAge").String(),
			Content:  firstNonEmpty(web.Get("text").String(), web.Get("content").String(), web.Get("snippet").String(), strings.Join(supportTexts[idx], "\n\n")),
			IsWebCtx: isCtx,
		})
	}
	return sources
}

func appendUniqueString(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

// appendServerToolUseFromGrounding converts grounding metadata into Anthropic
// server_tool_use + web_search_tool_result content blocks for non-streaming.
func appendServerToolUseFromGrounding(root gjson.Result, ensureContentArray func(), responseJSON *string) int {
	grounding := root.Get("response.candidates.0.groundingMetadata")
	if !grounding.Exists() {
		return 0
	}

	sources := collectGroundingSources(grounding)
	if len(sources) == 0 {
		return 0
	}

	resultsArr := `[]`
	searchResults := 0
	for _, src := range sources {
		if src.IsWebCtx {
			continue
		}
		entry := `{"type":"web_search_result"}`
		entry, _ = sjson.Set(entry, "url", src.URL)
		entry, _ = sjson.Set(entry, "title", src.Title)
		if src.PageAge != "" {
			entry, _ = sjson.Set(entry, "page_age", src.PageAge)
		}
		resultsArr, _ = sjson.SetRaw(resultsArr, "-1", entry)
		searchResults++
	}
	if searchResults == 0 {
		return 0
	}

	ensureContentArray()
	srvID := nextServerToolUseID()

	query := inferSearchQuery(grounding)
	srvBlock := `{"type":"server_tool_use","id":"","name":"web_search","input":{}}`
	srvBlock, _ = sjson.Set(srvBlock, "id", srvID)
	inputJSON := `{}`
	inputJSON, _ = sjson.Set(inputJSON, "query", query)
	srvBlock, _ = sjson.SetRaw(srvBlock, "input", inputJSON)
	*responseJSON, _ = sjson.SetRaw(*responseJSON, "content.-1", srvBlock)

	resultBlock := `{"type":"web_search_tool_result","tool_use_id":"","content":[]}`
	resultBlock, _ = sjson.Set(resultBlock, "tool_use_id", srvID)
	resultBlock, _ = sjson.SetRaw(resultBlock, "content", resultsArr)
	*responseJSON, _ = sjson.SetRaw(*responseJSON, "content.-1", resultBlock)

	supports := grounding.Get("groundingSupports")
	if supports.IsArray() && supports.Get("#").Int() > 0 {
		for _, support := range supports.Array() {
			text := support.Get("segment.text").String()
			if text == "" {
				continue
			}
			indices := support.Get("groundingChunkIndices")
			if !indices.IsArray() || indices.Get("#").Int() == 0 {
				continue
			}
			citationsArr := `[]`
			for _, idxR := range indices.Array() {
				idx := int(idxR.Int())
				if idx < 0 || idx >= len(sources) {
					continue
				}
				src := sources[idx]
				cite := `{"type":"web_search_result_location"}`
				cite, _ = sjson.Set(cite, "url", src.URL)
				cite, _ = sjson.Set(cite, "title", src.Title)
				cite, _ = sjson.Set(cite, "cited_text", text)
				citationsArr, _ = sjson.SetRaw(citationsArr, "-1", cite)
			}
			block := `{"type":"text","text":"","citations":[]}`
			block, _ = sjson.Set(block, "text", text)
			block, _ = sjson.SetRaw(block, "citations", citationsArr)
			*responseJSON, _ = sjson.SetRaw(*responseJSON, "content.-1", block)
		}
	}

	return 1
}

func appendWebFetchToolUseFromGrounding(root gjson.Result, ensureContentArray func(), responseJSON *string) int {
	grounding := root.Get("response.candidates.0.groundingMetadata")
	if !grounding.Exists() {
		return 0
	}

	sources := collectGroundingSources(grounding)
	if len(sources) == 0 {
		return 0
	}

	count := 0
	for _, src := range sources {
		if !src.IsWebCtx {
			continue
		}
		if strings.TrimSpace(src.URL) == "" && strings.TrimSpace(src.Content) == "" {
			continue
		}

		ensureContentArray()
		srvID := nextServerToolUseID()

		srvBlock := `{"type":"server_tool_use","id":"","name":"web_fetch","input":{}}`
		srvBlock, _ = sjson.Set(srvBlock, "id", srvID)
		inputJSON := `{}`
		if src.URL != "" {
			inputJSON, _ = sjson.Set(inputJSON, "url", src.URL)
		}
		srvBlock, _ = sjson.SetRaw(srvBlock, "input", inputJSON)
		*responseJSON, _ = sjson.SetRaw(*responseJSON, "content.-1", srvBlock)

		resultContent := buildWebFetchResultContent(src.URL, src.Title, firstNonEmpty(src.Content, src.Title))

		resultBlock := `{"type":"web_fetch_tool_result","tool_use_id":"","content":{}}`
		resultBlock, _ = sjson.Set(resultBlock, "tool_use_id", srvID)
		resultBlock, _ = sjson.SetRaw(resultBlock, "content", resultContent)
		*responseJSON, _ = sjson.SetRaw(*responseJSON, "content.-1", resultBlock)
		count++
	}

	return count
}

// emitCloseCurrentBlock closes the current streaming content block if one is open.
func emitCloseCurrentBlock(params *Params) string {
	if params.ResponseType == 0 {
		return ""
	}
	out := "event: content_block_stop\n"
	out += fmt.Sprintf("data: {\"type\":\"content_block_stop\",\"index\":%d}\n\n\n", params.ResponseIndex)
	params.ResponseIndex++
	params.ResponseType = 0
	return out
}

// emitServerToolUseBlock emits a server_tool_use content block for streaming.
func emitServerToolUseBlock(params *Params, toolName, inputValue, inputKey string) string {
	_, out := emitServerToolUseBlockWithInput(params, toolName, func(inputJSON string) string {
		if inputValue == "" {
			return inputJSON
		}
		inputJSON, _ = sjson.Set(inputJSON, inputKey, inputValue)
		return inputJSON
	})
	return out
}

func emitServerToolUseBlockWithInput(params *Params, toolName string, buildInput func(string) string) (string, string) {
	srvID := nextServerToolUseID()
	out := "event: content_block_start\n"
	block := fmt.Sprintf(`{"type":"content_block_start","index":%d,"content_block":{"type":"server_tool_use","id":"","name":"","input":{}}}`, params.ResponseIndex)
	block, _ = sjson.Set(block, "content_block.id", srvID)
	block, _ = sjson.Set(block, "content_block.name", toolName)
	out += fmt.Sprintf("data: %s\n\n\n", block)

	inputJSON := `{}`
	if buildInput != nil {
		inputJSON = buildInput(inputJSON)
	}
	if inputJSON != `{}` {
		out += "event: content_block_delta\n"
		delta := fmt.Sprintf(`{"type":"content_block_delta","index":%d,"delta":{"type":"input_json_delta","partial_json":""}}`, params.ResponseIndex)
		delta, _ = sjson.Set(delta, "delta.partial_json", inputJSON)
		out += fmt.Sprintf("data: %s\n\n\n", delta)
	}

	out += "event: content_block_stop\n"
	out += fmt.Sprintf("data: {\"type\":\"content_block_stop\",\"index\":%d}\n\n\n", params.ResponseIndex)
	params.ResponseIndex++
	params.ResponseType = 0
	params.HasContent = true

	if params.HasWebSearchTool && toolName == "web_search" {
		params.WebSearchRequests++
	}

	return srvID, out
}

func emitCodeExecutionToolUseBlock(params *Params, execCode gjson.Result) string {
	srvID, out := emitServerToolUseBlockWithInput(params, "code_execution", func(inputJSON string) string {
		inputJSON, _ = sjson.Set(inputJSON, "code", execCode.Get("code").String())
		if lang := strings.ToLower(execCode.Get("language").String()); lang != "" {
			inputJSON, _ = sjson.Set(inputJSON, "language", lang)
		}
		return inputJSON
	})
	params.LastCodeExecToolUseID = srvID
	return out
}

func buildCodeExecutionResultBlock(execResult gjson.Result, toolUseID string, use20250825 bool) string {
	outcome := execResult.Get("outcome").String()
	outputText := firstNonEmpty(execResult.Get("output").String(), execResult.Get("stderr").String(), execResult.Get("stdout").String())

	resultBlock := `{"type":"code_execution_tool_result","content":{}}`
	if toolUseID != "" {
		resultBlock, _ = sjson.Set(resultBlock, "tool_use_id", toolUseID)
	}
	if !use20250825 {
		if outcome == "OUTCOME_OK" || outcome == "" {
			content := `{"type":"code_execution_result"}`
			content, _ = sjson.Set(content, "output", outputText)
			resultBlock, _ = sjson.SetRaw(resultBlock, "content", content)
		} else {
			content := `{"type":"code_execution_tool_result_error","error_code":"execution_error"}`
			if outputText != "" {
				content, _ = sjson.Set(content, "message", outputText)
			}
			resultBlock, _ = sjson.SetRaw(resultBlock, "content", content)
		}
		return resultBlock
	}

	items := "[]"
	if outcome == "OUTCOME_OK" || outcome == "" {
		content := `{"type":"code_execution_output"}`
		if outputText != "" {
			content, _ = sjson.Set(content, "text", outputText)
			content, _ = sjson.Set(content, "content", outputText)
			content, _ = sjson.Set(content, "stdout", outputText)
		}
		items, _ = sjson.SetRaw(items, "-1", content)
	} else {
		content := `{"type":"code_execution_error","error_code":"execution_error"}`
		if outputText != "" {
			content, _ = sjson.Set(content, "text", outputText)
			content, _ = sjson.Set(content, "message", outputText)
			content, _ = sjson.Set(content, "stderr", outputText)
		}
		items, _ = sjson.SetRaw(items, "-1", content)
	}
	resultBlock, _ = sjson.SetRaw(resultBlock, "content", items)
	return resultBlock
}

// emitCodeExecutionResult emits a code execution result content block.
func emitCodeExecutionResult(params *Params, execResult gjson.Result) string {
	out := "event: content_block_start\n"
	block := fmt.Sprintf(`{"type":"content_block_start","index":%d,"content_block":{}}`, params.ResponseIndex)
	block, _ = sjson.SetRaw(block, "content_block", buildCodeExecutionResultBlock(execResult, params.LastCodeExecToolUseID, params.UseCodeExecution20250825))
	out += fmt.Sprintf("data: %s\n\n\n", block)

	out += "event: content_block_stop\n"
	out += fmt.Sprintf("data: {\"type\":\"content_block_stop\",\"index\":%d}\n\n\n", params.ResponseIndex)
	params.ResponseIndex++
	params.ResponseType = 0
	params.HasContent = true
	return out
}

// emitStreamingServerToolUseFromGrounding translates grounding metadata into
// Anthropic server_tool_use + web_search_tool_result streaming blocks.
func emitStreamingServerToolUseFromGrounding(grounding gjson.Result, params *Params) string {
	chunks := grounding.Get("groundingChunks")
	if !chunks.IsArray() || chunks.Get("#").Int() == 0 {
		return ""
	}

	type sourceEntry struct {
		URL      string
		Title    string
		PageAge  string
		IsWebCtx bool
	}
	sources := make([]sourceEntry, 0, int(chunks.Get("#").Int()))
	for _, chunk := range chunks.Array() {
		web := chunk.Get("web")
		isCtx := false
		if !web.Exists() {
			web = chunk.Get("retrievedContext")
			isCtx = true
		}
		sources = append(sources, sourceEntry{
			URL:      web.Get("uri").String(),
			Title:    web.Get("title").String(),
			IsWebCtx: isCtx,
		})
	}
	if len(sources) == 0 {
		return ""
	}

	out := ""
	out += emitCloseCurrentBlock(params)

	query := inferSearchQuery(grounding)

	srvID := nextServerToolUseID()
	params.WebSearchRequests++

	// server_tool_use block
	out += "event: content_block_start\n"
	srvBlock := fmt.Sprintf(`{"type":"content_block_start","index":%d,"content_block":{"type":"server_tool_use","id":"","name":"web_search","input":{}}}`, params.ResponseIndex)
	srvBlock, _ = sjson.Set(srvBlock, "content_block.id", srvID)
	out += fmt.Sprintf("data: %s\n\n\n", srvBlock)

	if query != "" {
		inputJSON := `{}`
		inputJSON, _ = sjson.Set(inputJSON, "query", query)
		out += "event: content_block_delta\n"
		delta := fmt.Sprintf(`{"type":"content_block_delta","index":%d,"delta":{"type":"input_json_delta","partial_json":""}}`, params.ResponseIndex)
		delta, _ = sjson.Set(delta, "delta.partial_json", inputJSON)
		out += fmt.Sprintf("data: %s\n\n\n", delta)
	}

	out += "event: content_block_stop\n"
	out += fmt.Sprintf("data: {\"type\":\"content_block_stop\",\"index\":%d}\n\n\n", params.ResponseIndex)
	params.ResponseIndex++

	// web_search_tool_result block
	resultsArr := `[]`
	for _, src := range sources {
		if src.IsWebCtx {
			continue
		}
		entry := `{"type":"web_search_result"}`
		entry, _ = sjson.Set(entry, "url", src.URL)
		entry, _ = sjson.Set(entry, "title", src.Title)
		if src.PageAge != "" {
			entry, _ = sjson.Set(entry, "page_age", src.PageAge)
		}
		resultsArr, _ = sjson.SetRaw(resultsArr, "-1", entry)
	}

	out += "event: content_block_start\n"
	resultBlock := fmt.Sprintf(`{"type":"content_block_start","index":%d,"content_block":{"type":"web_search_tool_result","tool_use_id":"","content":[]}}`, params.ResponseIndex)
	resultBlock, _ = sjson.Set(resultBlock, "content_block.tool_use_id", srvID)
	resultBlock, _ = sjson.SetRaw(resultBlock, "content_block.content", resultsArr)
	out += fmt.Sprintf("data: %s\n\n\n", resultBlock)

	out += "event: content_block_stop\n"
	out += fmt.Sprintf("data: {\"type\":\"content_block_stop\",\"index\":%d}\n\n\n", params.ResponseIndex)
	params.ResponseIndex++

	// Emit citation text blocks from groundingSupports
	supports := grounding.Get("groundingSupports")
	if supports.IsArray() && supports.Get("#").Int() > 0 {
		for _, support := range supports.Array() {
			text := support.Get("segment.text").String()
			if text == "" {
				continue
			}
			indices := support.Get("groundingChunkIndices")
			if !indices.IsArray() {
				continue
			}
			cited := make([]sourceEntry, 0)
			for _, idxR := range indices.Array() {
				idx := int(idxR.Int())
				if idx >= 0 && idx < len(sources) {
					cited = append(cited, sources[idx])
				}
			}
			if len(cited) == 0 {
				continue
			}

			citationsArr := `[]`
			for _, src := range cited {
				cite := `{"type":"web_search_result_location"}`
				cite, _ = sjson.Set(cite, "url", src.URL)
				cite, _ = sjson.Set(cite, "title", src.Title)
				cite, _ = sjson.Set(cite, "cited_text", text)
				citationsArr, _ = sjson.SetRaw(citationsArr, "-1", cite)
			}

			params.ResponseType = 1
			contentBlock := `{"type":"text","text":"","citations":[]}`
			contentBlock, _ = sjson.Set(contentBlock, "text", "")
			contentBlock, _ = sjson.SetRaw(contentBlock, "citations", citationsArr)

			startEvent := fmt.Sprintf(`{"type":"content_block_start","index":%d,"content_block":%s}`, params.ResponseIndex, contentBlock)
			out += fmt.Sprintf("event: content_block_start\ndata: %s\n\n\n", startEvent)

			textDelta := fmt.Sprintf(`{"type":"content_block_delta","index":%d,"delta":{"type":"text_delta","text":""}}`, params.ResponseIndex)
			textDelta, _ = sjson.Set(textDelta, "delta.text", text)
			out += fmt.Sprintf("event: content_block_delta\ndata: %s\n\n\n", textDelta)

			params.HasContent = true
		}
	}

	return out
}

func emitStreamingWebFetchToolUseFromGrounding(grounding gjson.Result, params *Params) string {
	sources := collectGroundingSources(grounding)
	if len(sources) == 0 {
		return ""
	}

	out := ""
	out += emitCloseCurrentBlock(params)
	emitted := 0

	for _, src := range sources {
		if !src.IsWebCtx {
			continue
		}
		if strings.TrimSpace(src.URL) == "" && strings.TrimSpace(src.Content) == "" {
			continue
		}

		srvID := nextServerToolUseID()
		params.WebFetchRequests++

		out += "event: content_block_start\n"
		srvBlock := fmt.Sprintf(`{"type":"content_block_start","index":%d,"content_block":{"type":"server_tool_use","id":"","name":"web_fetch","input":{}}}`, params.ResponseIndex)
		srvBlock, _ = sjson.Set(srvBlock, "content_block.id", srvID)
		out += fmt.Sprintf("data: %s\n\n\n", srvBlock)

		if src.URL != "" {
			inputJSON := `{}`
			inputJSON, _ = sjson.Set(inputJSON, "url", src.URL)
			out += "event: content_block_delta\n"
			delta := fmt.Sprintf(`{"type":"content_block_delta","index":%d,"delta":{"type":"input_json_delta","partial_json":""}}`, params.ResponseIndex)
			delta, _ = sjson.Set(delta, "delta.partial_json", inputJSON)
			out += fmt.Sprintf("data: %s\n\n\n", delta)
		}

		out += "event: content_block_stop\n"
		out += fmt.Sprintf("data: {\"type\":\"content_block_stop\",\"index\":%d}\n\n\n", params.ResponseIndex)
		params.ResponseIndex++

		resultContent := buildWebFetchResultContent(src.URL, src.Title, firstNonEmpty(src.Content, src.Title))

		out += "event: content_block_start\n"
		resultBlock := fmt.Sprintf(`{"type":"content_block_start","index":%d,"content_block":{"type":"web_fetch_tool_result","tool_use_id":"","content":{}}}`, params.ResponseIndex)
		resultBlock, _ = sjson.Set(resultBlock, "content_block.tool_use_id", srvID)
		resultBlock, _ = sjson.SetRaw(resultBlock, "content_block.content", resultContent)
		out += fmt.Sprintf("data: %s\n\n\n", resultBlock)

		out += "event: content_block_stop\n"
		out += fmt.Sprintf("data: {\"type\":\"content_block_stop\",\"index\":%d}\n\n\n", params.ResponseIndex)
		params.ResponseIndex++
		params.HasContent = true
		emitted++
	}

	if emitted == 0 {
		return ""
	}

	return out
}

func inferSearchQuery(grounding gjson.Result) string {
	if ep := grounding.Get("searchEntryPoint.renderedContent"); ep.Exists() {
		raw := ep.String()
		if idx := strings.Index(raw, "q="); idx >= 0 {
			q := raw[idx+2:]
			if end := strings.IndexAny(q, "&\"' "); end >= 0 {
				q = q[:end]
			}
			if decoded, err := url.QueryUnescape(q); err == nil && decoded != "" {
				return decoded
			}
		}
	}
	if supports := grounding.Get("groundingSupports"); supports.IsArray() {
		for _, s := range supports.Array() {
			if text := s.Get("segment.text").String(); text != "" {
				if len(text) > 100 {
					return text[:100]
				}
				return text
			}
		}
	}
	return "web search"
}

// buildWebFetchResultContent builds a Claude-compatible web_fetch_result content object
// with the nested document structure: { type, url, content: { type: "document", source, title }, retrieved_at }.
func buildWebFetchResultContent(fetchURL, title, data string) string {
	result := `{"type":"web_fetch_result"}`
	if fetchURL != "" {
		result, _ = sjson.Set(result, "url", fetchURL)
	}

	doc := `{"type":"document","source":{"type":"text","media_type":"text/plain","data":""}}`
	doc, _ = sjson.Set(doc, "source.data", data)
	if title != "" {
		doc, _ = sjson.Set(doc, "title", title)
	}
	result, _ = sjson.SetRaw(result, "content", doc)
	result, _ = sjson.Set(result, "retrieved_at", time.Now().UTC().Format(time.RFC3339))
	return result
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func appendGroundingCitations(root gjson.Result, ensureContentArray func(), responseJSON *string) {
	grounding := root.Get("response.candidates.0.groundingMetadata")
	if !grounding.Exists() {
		return
	}

	chunks := grounding.Get("groundingChunks")
	supports := grounding.Get("groundingSupports")

	if !chunks.IsArray() || chunks.Get("#").Int() == 0 {
		return
	}

	type sourceEntry struct {
		URL   string
		Title string
	}
	sources := make([]sourceEntry, 0, int(chunks.Get("#").Int()))
	for _, chunk := range chunks.Array() {
		web := chunk.Get("web")
		if !web.Exists() {
			web = chunk.Get("retrievedContext")
		}
		sources = append(sources, sourceEntry{
			URL:   web.Get("uri").String(),
			Title: web.Get("title").String(),
		})
	}

	if !supports.IsArray() || supports.Get("#").Int() == 0 {
		if len(sources) > 0 {
			ensureContentArray()
			citationsJSON := `[]`
			for i, src := range sources {
				cite := `{"type":"web_search_result"}`
				cite, _ = sjson.Set(cite, "url", src.URL)
				cite, _ = sjson.Set(cite, "title", src.Title)
				cite, _ = sjson.Set(cite, "index", i)
				citationsJSON, _ = sjson.SetRaw(citationsJSON, "-1", cite)
			}
			block := `{"type":"text","text":"","citations":[]}`
			block, _ = sjson.Set(block, "text", "Sources referenced in this response.")
			block, _ = sjson.SetRaw(block, "citations", citationsJSON)
			*responseJSON, _ = sjson.SetRaw(*responseJSON, "content.-1", block)
		}
		return
	}

	for _, support := range supports.Array() {
		segment := support.Get("segment")
		text := segment.Get("text").String()
		if text == "" {
			continue
		}
		indices := support.Get("groundingChunkIndices")
		if !indices.IsArray() || indices.Get("#").Int() == 0 {
			continue
		}
		ensureContentArray()
		citationsJSON := `[]`
		for _, idxResult := range indices.Array() {
			idx := int(idxResult.Int())
			if idx < 0 || idx >= len(sources) {
				continue
			}
			src := sources[idx]
			cite := `{"type":"web_search_result"}`
			cite, _ = sjson.Set(cite, "url", src.URL)
			cite, _ = sjson.Set(cite, "title", src.Title)
			cite, _ = sjson.Set(cite, "cited_text", text)
			citationsJSON, _ = sjson.SetRaw(citationsJSON, "-1", cite)
		}
		block := `{"type":"text","text":"","citations":[]}`
		block, _ = sjson.Set(block, "text", text)
		block, _ = sjson.SetRaw(block, "citations", citationsJSON)
		*responseJSON, _ = sjson.SetRaw(*responseJSON, "content.-1", block)
	}
}

func ClaudeTokenCount(ctx context.Context, count int64) string {
	return fmt.Sprintf(`{"input_tokens":%d}`, count)
}
