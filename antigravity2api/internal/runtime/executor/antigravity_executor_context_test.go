package executor

import (
	"context"
	"net/http"
	"testing"

	cliproxyexecutor "github.com/router-for-me/antigravity2api/sdk/cliproxy/executor"
)

func TestUpstreamRequestAlt_StripsResponsesCompact(t *testing.T) {
	if got := upstreamRequestAlt("responses/compact"); got != "" {
		t.Fatalf("upstreamRequestAlt(responses/compact) = %q, want empty", got)
	}
	if got := upstreamRequestAlt("sse"); got != "sse" {
		t.Fatalf("upstreamRequestAlt(sse) = %q, want sse", got)
	}
}

func TestResponseTranslatorContext_ForwardsAnthropicHints(t *testing.T) {
	opts := cliproxyexecutor.Options{
		Alt: "responses/compact",
		Headers: http.Header{
			"Anthropic-Beta":    {"code-execution-2025-08-25"},
			"Anthropic-Version": {"2023-06-01"},
		},
	}
	ctx := responseTranslatorContext(context.Background(), opts)
	if got, _ := ctx.Value("alt").(string); got != "responses/compact" {
		t.Fatalf("alt ctx value = %q", got)
	}
	if got, _ := ctx.Value("anthropic-beta").(string); got != "code-execution-2025-08-25" {
		t.Fatalf("anthropic-beta ctx value = %q", got)
	}
	if got, _ := ctx.Value("anthropic-version").(string); got != "2023-06-01" {
		t.Fatalf("anthropic-version ctx value = %q", got)
	}
}
