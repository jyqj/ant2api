package executor

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	cliproxyauth "github.com/router-for-me/antigravity2api/sdk/cliproxy/auth"
	cliproxyexecutor "github.com/router-for-me/antigravity2api/sdk/cliproxy/executor"
	sdktranslator "github.com/router-for-me/antigravity2api/sdk/translator"
)

func TestAntigravityCountTokens_RuntimeShape(t *testing.T) {
	var (
		gotPath   string
		gotMethod string
		gotHeader http.Header
		gotBody   map[string]any
	)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1internal:countTokens" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{}`))
			return
		}
		gotPath = r.URL.String()
		gotMethod = r.Method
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
		_, _ = w.Write([]byte(`{"totalTokens":123}`))
	}))
	defer upstream.Close()

	executor := &AntigravityExecutor{}
	auth := &cliproxyauth.Auth{
		ID:       "auth-counttokens-runtime-test",
		Provider: "antigravity",
		Metadata: map[string]any{
			"access_token":       "live-token",
			"expired":            "2999-01-01T00:00:00Z",
			"project_id":         "runtime-project-123",
			"device_fingerprint": "11111111-2222-3333-4444-555555555555",
			"base_url":           upstream.URL,
			"metadata_version":   "1.20.5",
		},
	}

	req := cliproxyexecutor.Request{
		Model: "gemini-2.5-pro",
		Payload: []byte(`{
			"project":"should-be-removed",
			"model":"should-be-removed",
			"request":{
				"safetySettings":[{"category":"HARM_CATEGORY_HATE_SPEECH","threshold":"BLOCK_NONE"}],
				"contents":[{"role":"user","parts":[{"text":"Count these tokens"}]}]
			}
		}`),
		Format: sdktranslator.FromString("gemini"),
	}

	resp, err := executor.CountTokens(context.Background(), auth, req, cliproxyexecutor.Options{
		SourceFormat: sdktranslator.FromString("gemini"),
	})
	if err != nil {
		t.Fatalf("CountTokens error: %v", err)
	}
	if string(resp.Payload) != `{"totalTokens":123}` {
		t.Fatalf("payload = %s", string(resp.Payload))
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("method = %q", gotMethod)
	}
	if gotPath != "/v1internal:countTokens" {
		t.Fatalf("path = %q", gotPath)
	}
	if got := gotHeader.Get("Content-Type"); got != "application/json" {
		t.Fatalf("content-type = %q", got)
	}
	if got := gotHeader.Get("Authorization"); got != "Bearer live-token" {
		t.Fatalf("authorization = %q", got)
	}
	if got := gotHeader.Get("X-Goog-User-Project"); got != "" {
		t.Fatalf("unexpected X-Goog-User-Project = %q", got)
	}
	if got := gotHeader.Get("x-goog-request-params"); got != "" {
		t.Fatalf("unexpected x-goog-request-params = %q", got)
	}
	if got := gotHeader.Get("X-Goog-Api-Client"); got != "" {
		t.Fatalf("unexpected X-Goog-Api-Client = %q", got)
	}
	if _, ok := gotBody["project"]; ok {
		t.Fatalf("project should be removed: %#v", gotBody["project"])
	}
	if _, ok := gotBody["model"]; ok {
		t.Fatalf("model should be removed: %#v", gotBody["model"])
	}
	request, ok := gotBody["request"].(map[string]any)
	if !ok {
		t.Fatalf("request missing or invalid: %#v", gotBody["request"])
	}
	if _, ok := request["safetySettings"]; ok {
		t.Fatalf("request.safetySettings should be removed: %#v", request["safetySettings"])
	}
}
