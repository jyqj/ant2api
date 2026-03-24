package antigravity

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchLoadCodeAssistState_RuntimeShape(t *testing.T) {
	var (
		gotMethod string
		gotPath   string
		gotHeader http.Header
		gotBody   map[string]any
	)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.String()
		gotHeader = r.Header.Clone()
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		_ = r.Body.Close()
		if err := json.Unmarshal(raw, &gotBody); err != nil {
			t.Fatalf("unmarshal body: %v; raw=%s", err, string(raw))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"cloudaicompanionProject":"runtime-project-123","currentTier":{"id":"standard-tier","name":"Antigravity Standard"},"paidTier":{"id":"paid-tier","name":"Paid"}}`)
	}))
	defer upstream.Close()

	client := &http.Client{Transport: &rewriteTransport{target: upstream, base: http.DefaultTransport}}
	auth := &AntigravityAuth{httpClient: client}

	state, err := auth.FetchLoadCodeAssistState(context.Background(), "live-token")
	if err != nil {
		t.Fatalf("FetchLoadCodeAssistState error: %v", err)
	}
	if state == nil {
		t.Fatal("state is nil")
	}
	if state.ProjectID != "runtime-project-123" {
		t.Fatalf("projectID = %q", state.ProjectID)
	}
	if state.UserTierID != "paid-tier" {
		t.Fatalf("userTierID = %q", state.UserTierID)
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("method = %q", gotMethod)
	}
	if gotPath != "/v1internal:loadCodeAssist" {
		t.Fatalf("path = %q", gotPath)
	}
	if got := gotHeader.Get("Authorization"); got != "Bearer live-token" {
		t.Fatalf("authorization = %q", got)
	}
	if got := gotHeader.Get("Content-Type"); got != "application/json" {
		t.Fatalf("content-type = %q", got)
	}
	if got := gotHeader.Get("User-Agent"); got != CurrentAPIUserAgent() {
		t.Fatalf("user-agent = %q", got)
	}
	if got := gotHeader.Get("X-Goog-Api-Client"); got != "" {
		t.Fatalf("unexpected X-Goog-Api-Client = %q", got)
	}
	if got := gotHeader.Get("Client-Metadata"); got != "" {
		t.Fatalf("unexpected Client-Metadata = %q", got)
	}
	if got := gotHeader.Get("x-cloudaicompanion-trace-id"); got != "" {
		t.Fatalf("unexpected x-cloudaicompanion-trace-id = %q", got)
	}
	meta, ok := gotBody["metadata"].(map[string]any)
	if !ok {
		t.Fatalf("body.metadata = %#v", gotBody["metadata"])
	}
	if meta["ideType"] != StartupIdeType {
		t.Fatalf("metadata.ideType = %#v", meta["ideType"])
	}
}
