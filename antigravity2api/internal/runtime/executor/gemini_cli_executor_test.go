package executor

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/router-for-me/antigravity2api/internal/runtime/geminicli"
	cliproxyauth "github.com/router-for-me/antigravity2api/sdk/cliproxy/auth"
)

func TestGeminiCLIExecutorPrepareRequestSetsAuthAndHeaders(t *testing.T) {
	exec := NewGeminiCLIExecutor(nil)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "https://example.com", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	auth := &cliproxyauth.Auth{
		Provider: "gemini-cli",
		Metadata: map[string]any{
			"access_token":  "test-access",
			"refresh_token": "test-refresh",
			"token_type":    "Bearer",
		},
	}
	if err = exec.PrepareRequest(req, auth); err != nil {
		t.Fatalf("PrepareRequest: %v", err)
	}
	if got := req.Header.Get("Authorization"); got != "Bearer test-access" {
		t.Fatalf("authorization = %q", got)
	}
	if got := req.Header.Get("X-Goog-Api-Client"); got == "" {
		t.Fatal("missing X-Goog-Api-Client header")
	}
	if got := req.Header.Get("User-Agent"); !strings.HasPrefix(got, "GeminiCLI/") {
		t.Fatalf("user-agent = %q", got)
	}
}

func TestResolveGeminiProjectIDUsesVirtualCredential(t *testing.T) {
	shared := geminicli.NewSharedCredential("primary", "tester@example.com", map[string]any{
		"project_id": "proj-a, proj-b",
	}, []string{"proj-a", "proj-b"})
	auth := &cliproxyauth.Auth{
		Provider: "gemini-cli",
		Metadata: map[string]any{"project_id": "proj-a"},
		Runtime:  geminicli.NewVirtualCredential("proj-b", shared),
	}
	if got := resolveGeminiProjectID(auth); got != "proj-b" {
		t.Fatalf("resolveGeminiProjectID() = %q, want %q", got, "proj-b")
	}
}
