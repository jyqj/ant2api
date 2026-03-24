package claude

import (
	"context"
	"strings"
	"testing"

	"github.com/router-for-me/antigravity2api/internal/cache"
	"github.com/tidwall/gjson"
)

// ============================================================================
// Signature Caching Tests
// ============================================================================

func TestConvertAntigravityResponseToClaude_ParamsInitialized(t *testing.T) {
	cache.ClearSignatureCache("")

	// Request with user message - should initialize params
	requestJSON := []byte(`{
		"messages": [
			{"role": "user", "content": [{"type": "text", "text": "Hello world"}]}
		]
	}`)

	// First response chunk with thinking
	responseJSON := []byte(`{
		"response": {
			"candidates": [{
				"content": {
					"parts": [{"text": "Let me think...", "thought": true}]
				}
			}]
		}
	}`)

	var param any
	ctx := context.Background()
	ConvertAntigravityResponseToClaude(ctx, "claude-sonnet-4-5-thinking", requestJSON, requestJSON, responseJSON, &param)

	params := param.(*Params)
	if !params.HasFirstResponse {
		t.Error("HasFirstResponse should be set after first chunk")
	}
	if params.CurrentThinkingText.Len() == 0 {
		t.Error("Thinking text should be accumulated")
	}
}

func TestConvertAntigravityResponseToClaude_ThinkingTextAccumulated(t *testing.T) {
	cache.ClearSignatureCache("")

	requestJSON := []byte(`{
		"messages": [{"role": "user", "content": [{"type": "text", "text": "Test"}]}]
	}`)

	// First thinking chunk
	chunk1 := []byte(`{
		"response": {
			"candidates": [{
				"content": {
					"parts": [{"text": "First part of thinking...", "thought": true}]
				}
			}]
		}
	}`)

	// Second thinking chunk (continuation)
	chunk2 := []byte(`{
		"response": {
			"candidates": [{
				"content": {
					"parts": [{"text": " Second part of thinking...", "thought": true}]
				}
			}]
		}
	}`)

	var param any
	ctx := context.Background()

	// Process first chunk - starts new thinking block
	ConvertAntigravityResponseToClaude(ctx, "claude-sonnet-4-5-thinking", requestJSON, requestJSON, chunk1, &param)
	params := param.(*Params)

	if params.CurrentThinkingText.Len() == 0 {
		t.Error("Thinking text should be accumulated after first chunk")
	}

	// Process second chunk - continues thinking block
	ConvertAntigravityResponseToClaude(ctx, "claude-sonnet-4-5-thinking", requestJSON, requestJSON, chunk2, &param)

	text := params.CurrentThinkingText.String()
	if !strings.Contains(text, "First part") || !strings.Contains(text, "Second part") {
		t.Errorf("Thinking text should accumulate both parts, got: %s", text)
	}
}

func TestConvertAntigravityResponseToClaude_SignatureCached(t *testing.T) {
	cache.ClearSignatureCache("")

	requestJSON := []byte(`{
		"model": "claude-sonnet-4-5-thinking",
		"messages": [{"role": "user", "content": [{"type": "text", "text": "Cache test"}]}]
	}`)

	// Thinking chunk
	thinkingChunk := []byte(`{
		"response": {
			"candidates": [{
				"content": {
					"parts": [{"text": "My thinking process here", "thought": true}]
				}
			}]
		}
	}`)

	// Signature chunk
	validSignature := "abc123validSignature1234567890123456789012345678901234567890"
	signatureChunk := []byte(`{
		"response": {
			"candidates": [{
				"content": {
					"parts": [{"text": "", "thought": true, "thoughtSignature": "` + validSignature + `"}]
				}
			}]
		}
	}`)

	var param any
	ctx := context.Background()

	// Process thinking chunk
	ConvertAntigravityResponseToClaude(ctx, "claude-sonnet-4-5-thinking", requestJSON, requestJSON, thinkingChunk, &param)
	params := param.(*Params)
	thinkingText := params.CurrentThinkingText.String()

	if thinkingText == "" {
		t.Fatal("Thinking text should be accumulated")
	}

	// Process signature chunk - should cache the signature
	ConvertAntigravityResponseToClaude(ctx, "claude-sonnet-4-5-thinking", requestJSON, requestJSON, signatureChunk, &param)

	// Verify signature was cached
	cachedSig := cache.GetCachedSignature("claude-sonnet-4-5-thinking", thinkingText)
	if cachedSig != validSignature {
		t.Errorf("Expected cached signature '%s', got '%s'", validSignature, cachedSig)
	}

	// Verify thinking text was reset after caching
	if params.CurrentThinkingText.Len() != 0 {
		t.Error("Thinking text should be reset after signature is cached")
	}
}

func TestConvertAntigravityResponseToClaude_MultipleThinkingBlocks(t *testing.T) {
	cache.ClearSignatureCache("")

	requestJSON := []byte(`{
		"model": "claude-sonnet-4-5-thinking",
		"messages": [{"role": "user", "content": [{"type": "text", "text": "Multi block test"}]}]
	}`)

	validSig1 := "signature1_12345678901234567890123456789012345678901234567"
	validSig2 := "signature2_12345678901234567890123456789012345678901234567"

	// First thinking block with signature
	block1Thinking := []byte(`{
		"response": {
			"candidates": [{
				"content": {
					"parts": [{"text": "First thinking block", "thought": true}]
				}
			}]
		}
	}`)
	block1Sig := []byte(`{
		"response": {
			"candidates": [{
				"content": {
					"parts": [{"text": "", "thought": true, "thoughtSignature": "` + validSig1 + `"}]
				}
			}]
		}
	}`)

	// Text content (breaks thinking)
	textBlock := []byte(`{
		"response": {
			"candidates": [{
				"content": {
					"parts": [{"text": "Regular text output"}]
				}
			}]
		}
	}`)

	// Second thinking block with signature
	block2Thinking := []byte(`{
		"response": {
			"candidates": [{
				"content": {
					"parts": [{"text": "Second thinking block", "thought": true}]
				}
			}]
		}
	}`)
	block2Sig := []byte(`{
		"response": {
			"candidates": [{
				"content": {
					"parts": [{"text": "", "thought": true, "thoughtSignature": "` + validSig2 + `"}]
				}
			}]
		}
	}`)

	var param any
	ctx := context.Background()

	// Process first thinking block
	ConvertAntigravityResponseToClaude(ctx, "claude-sonnet-4-5-thinking", requestJSON, requestJSON, block1Thinking, &param)
	params := param.(*Params)
	firstThinkingText := params.CurrentThinkingText.String()

	ConvertAntigravityResponseToClaude(ctx, "claude-sonnet-4-5-thinking", requestJSON, requestJSON, block1Sig, &param)

	// Verify first signature cached
	if cache.GetCachedSignature("claude-sonnet-4-5-thinking", firstThinkingText) != validSig1 {
		t.Error("First thinking block signature should be cached")
	}

	// Process text (transitions out of thinking)
	ConvertAntigravityResponseToClaude(ctx, "claude-sonnet-4-5-thinking", requestJSON, requestJSON, textBlock, &param)

	// Process second thinking block
	ConvertAntigravityResponseToClaude(ctx, "claude-sonnet-4-5-thinking", requestJSON, requestJSON, block2Thinking, &param)
	secondThinkingText := params.CurrentThinkingText.String()

	ConvertAntigravityResponseToClaude(ctx, "claude-sonnet-4-5-thinking", requestJSON, requestJSON, block2Sig, &param)

	// Verify second signature cached
	if cache.GetCachedSignature("claude-sonnet-4-5-thinking", secondThinkingText) != validSig2 {
		t.Error("Second thinking block signature should be cached")
	}
}

func TestConvertAntigravityResponseToClaudeNonStream_ToolUseIDPreserved(t *testing.T) {
	requestJSON := []byte(`{
		"model": "claude-sonnet-4-5",
		"messages": [{"role": "user", "content": [{"type": "text", "text": "run ls"}]}]
	}`)
	responseJSON := []byte(`{
		"response": {
			"candidates": [{
				"content": {
					"parts": [{
						"functionCall": {
							"id": "bash-run-123",
							"name": "bash",
							"args": {"command": "ls"}
						}
					}]
				}
			}],
			"usageMetadata": {
				"promptTokenCount": 10,
				"candidatesTokenCount": 4,
				"totalTokenCount": 14
			}
		}
	}`)

	out := ConvertAntigravityResponseToClaudeNonStream(context.Background(), "claude-sonnet-4-5", requestJSON, requestJSON, responseJSON, nil)
	if got := gjson.Get(out, "content.0.id").String(); got != "bash-run-123" {
		t.Fatalf("tool_use id = %q, want bash-run-123", got)
	}
}

func TestConvertAntigravityResponseToClaudeNonStream_ToolUseIDFallsBackToNamePrefix(t *testing.T) {
	requestJSON := []byte(`{
		"model": "claude-sonnet-4-5",
		"messages": [{"role": "user", "content": [{"type": "text", "text": "run pwd"}]}]
	}`)
	responseJSON := []byte(`{
		"response": {
			"candidates": [{
				"content": {
					"parts": [{
						"functionCall": {
							"name": "bash",
							"args": {"command": "pwd"}
						}
					}]
				}
			}],
			"usageMetadata": {
				"promptTokenCount": 10,
				"candidatesTokenCount": 4,
				"totalTokenCount": 14
			}
		}
	}`)

	out := ConvertAntigravityResponseToClaudeNonStream(context.Background(), "claude-sonnet-4-5", requestJSON, requestJSON, responseJSON, nil)
	got := gjson.Get(out, "content.0.id").String()
	if !strings.HasPrefix(got, "bash-") {
		t.Fatalf("tool_use id = %q, want prefix bash-", got)
	}
	if got == "tool_1" {
		t.Fatal("tool_use id should no longer use generic tool_N format")
	}
}

func TestConvertAntigravityResponseToClaudeNonStream_WebFetchPauseTurn(t *testing.T) {
	requestJSON := []byte(`{
		"model": "claude-sonnet-4-5",
		"tools": [{"type": "web_fetch_20260209"}],
		"messages": [{"role": "user", "content": [{"type": "text", "text": "Fetch this URL"}]}]
	}`)
	responseJSON := []byte(`{
		"response": {
			"responseId": "resp_fetch_1",
			"modelVersion": "claude-sonnet-4-5",
			"candidates": [{
				"finishReason": "PAUSE",
				"content": {"parts": []},
				"groundingMetadata": {
					"groundingChunks": [{
						"retrievedContext": {
							"uri": "https://example.com/doc",
							"title": "Example Doc",
							"text": "Fetched document body"
						}
					}],
					"groundingSupports": [{
						"segment": {"text": "Fetched document body"},
						"groundingChunkIndices": [0]
					}]
				}
			}],
			"usageMetadata": {
				"promptTokenCount": 10,
				"candidatesTokenCount": 4,
				"totalTokenCount": 14
			}
		}
	}`)

	out := ConvertAntigravityResponseToClaudeNonStream(context.Background(), "claude-sonnet-4-5", requestJSON, requestJSON, responseJSON, nil)

	if got := gjson.Get(out, "stop_reason").String(); got != "pause_turn" {
		t.Fatalf("stop_reason = %q, want pause_turn", got)
	}
	if got := gjson.Get(out, "content.0.type").String(); got != "server_tool_use" {
		t.Fatalf("content.0.type = %q, want server_tool_use", got)
	}
	if got := gjson.Get(out, "content.0.name").String(); got != "web_fetch" {
		t.Fatalf("content.0.name = %q, want web_fetch", got)
	}
	if got := gjson.Get(out, "content.1.type").String(); got != "web_fetch_tool_result" {
		t.Fatalf("content.1.type = %q, want web_fetch_tool_result", got)
	}
	if got := gjson.Get(out, "content.1.content.type").String(); got != "web_fetch_result" {
		t.Fatalf("content.1.content.type = %q, want web_fetch_result", got)
	}
	if got := gjson.Get(out, "content.1.content.url").String(); got != "https://example.com/doc" {
		t.Fatalf("content.1.content.url = %q, want https://example.com/doc", got)
	}
	if got := gjson.Get(out, "content.1.content.content.type").String(); got != "document" {
		t.Fatalf("content.1.content.content.type = %q, want document", got)
	}
	if got := gjson.Get(out, "content.1.content.content.source.data").String(); got != "Fetched document body" {
		t.Fatalf("content.1.content.content.source.data = %q, want fetched body", got)
	}
	if got := gjson.Get(out, "usage.server_tool_use.web_fetch_requests").Int(); got != 1 {
		t.Fatalf("usage.server_tool_use.web_fetch_requests = %d, want 1", got)
	}
}

func TestConvertAntigravityResponseToClaude_StreamWebFetchPauseTurn(t *testing.T) {
	requestJSON := []byte(`{
		"model": "claude-sonnet-4-5",
		"tools": [{"type": "web_fetch_20260209"}],
		"messages": [{"role": "user", "content": [{"type": "text", "text": "Fetch this URL"}]}]
	}`)
	responseJSON := []byte(`{
		"response": {
			"responseId": "resp_fetch_stream_1",
			"modelVersion": "claude-sonnet-4-5",
			"candidates": [{
				"finishReason": "PAUSE_TURN",
				"content": {"parts": []},
				"groundingMetadata": {
					"groundingChunks": [{
						"retrievedContext": {
							"uri": "https://example.com/doc",
							"title": "Example Doc",
							"text": "Fetched document body"
						}
					}]
				}
			}],
			"usageMetadata": {
				"promptTokenCount": 10,
				"candidatesTokenCount": 4,
				"totalTokenCount": 14
			}
		}
	}`)

	var param any
	out := ConvertAntigravityResponseToClaude(context.Background(), "claude-sonnet-4-5", requestJSON, requestJSON, responseJSON, &param)
	joined := strings.Join(out, "")

	if !strings.Contains(joined, `"name":"web_fetch"`) {
		t.Fatalf("stream output missing web_fetch server_tool_use: %s", joined)
	}
	if !strings.Contains(joined, `"type":"web_fetch_tool_result"`) {
		t.Fatalf("stream output missing web_fetch_tool_result: %s", joined)
	}
	if !strings.Contains(joined, `"stop_reason":"pause_turn"`) {
		t.Fatalf("stream output missing pause_turn: %s", joined)
	}
	if !strings.Contains(joined, `"web_fetch_requests":1`) {
		t.Fatalf("stream output missing web_fetch usage: %s", joined)
	}
}

func TestConvertAntigravityResponseToClaudeNonStream_CodeExecution20250825(t *testing.T) {
	requestJSON := []byte(`{
		"model": "claude-sonnet-4-5",
		"tools": [{"type": "code_execution_20250825"}],
		"messages": [{"role": "user", "content": [{"type": "text", "text": "Run code"}]}]
	}`)
	responseJSON := []byte(`{
		"response": {
			"responseId": "resp_codeexec_1",
			"modelVersion": "claude-sonnet-4-5",
			"candidates": [{
				"content": {
					"parts": [
						{"executableCode": {"language": "PYTHON", "code": "print(42)"}},
						{"codeExecutionResult": {"outcome": "OUTCOME_OK", "output": "42\n"}}
					]
				}
			}],
			"usageMetadata": {
				"promptTokenCount": 12,
				"candidatesTokenCount": 5,
				"totalTokenCount": 17
			}
		}
	}`)

	out := ConvertAntigravityResponseToClaudeNonStream(context.Background(), "claude-sonnet-4-5", requestJSON, requestJSON, responseJSON, nil)
	toolUseID := gjson.Get(out, "content.0.id").String()
	if toolUseID == "" {
		t.Fatal("missing code execution server_tool_use id")
	}
	if got := gjson.Get(out, "content.1.type").String(); got != "code_execution_tool_result" {
		t.Fatalf("content.1.type = %q, want code_execution_tool_result", got)
	}
	if got := gjson.Get(out, "content.1.tool_use_id").String(); got != toolUseID {
		t.Fatalf("content.1.tool_use_id = %q, want %q", got, toolUseID)
	}
	if got := gjson.Get(out, "content.1.content.0.type").String(); got != "code_execution_output" {
		t.Fatalf("content.1.content.0.type = %q, want code_execution_output", got)
	}
	if got := gjson.Get(out, "content.1.content.0.text").String(); got != "42\n" {
		t.Fatalf("content.1.content.0.text = %q, want 42\\n", got)
	}
}

func TestConvertAntigravityResponseToClaude_StreamCodeExecution20250825(t *testing.T) {
	requestJSON := []byte(`{
		"model": "claude-sonnet-4-5",
		"tools": [{"type": "code_execution_20250825"}],
		"messages": [{"role": "user", "content": [{"type": "text", "text": "Run code"}]}]
	}`)
	responseJSON := []byte(`{
		"response": {
			"responseId": "resp_codeexec_stream_1",
			"modelVersion": "claude-sonnet-4-5",
			"candidates": [{
				"finishReason": "STOP",
				"content": {
					"parts": [
						{"executableCode": {"language": "PYTHON", "code": "print(42)"}},
						{"codeExecutionResult": {"outcome": "OUTCOME_OK", "output": "42\n"}}
					]
				}
			}],
			"usageMetadata": {
				"promptTokenCount": 12,
				"candidatesTokenCount": 5,
				"totalTokenCount": 17
			}
		}
	}`)

	var param any
	out := ConvertAntigravityResponseToClaude(context.Background(), "claude-sonnet-4-5", requestJSON, requestJSON, responseJSON, &param)
	joined := strings.Join(out, "")
	if !strings.Contains(joined, `"type":"code_execution_tool_result"`) {
		t.Fatalf("stream output missing code_execution_tool_result: %s", joined)
	}
	if !strings.Contains(joined, `"type":"code_execution_output"`) {
		t.Fatalf("stream output missing code_execution_output: %s", joined)
	}
	if !strings.Contains(joined, `"tool_use_id":"srvtoolu_`) {
		t.Fatalf("stream output missing linked tool_use_id: %s", joined)
	}
}
