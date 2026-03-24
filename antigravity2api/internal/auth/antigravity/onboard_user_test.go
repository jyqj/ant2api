package antigravity

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

type rewriteTransport struct {
	target *httptest.Server
	base   http.RoundTripper
}

func (r *rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	parsed, err := url.Parse(r.target.URL)
	if err != nil {
		return nil, err
	}
	clone.URL.Scheme = parsed.Scheme
	clone.URL.Host = parsed.Host
	clone.Host = ""
	return r.base.RoundTrip(clone)
}

func TestOnboardUser_RuntimeShape(t *testing.T) {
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
		_, _ = io.WriteString(w, `{"done":true,"response":{"cloudaicompanionProject":{"id":"runtime-project-123"}}}`)
	}))
	defer upstream.Close()

	client := &http.Client{Transport: &rewriteTransport{target: upstream, base: http.DefaultTransport}}
	auth := &AntigravityAuth{httpClient: client}

	projectID, err := auth.OnboardUser(context.Background(), "live-token", "standard-tier")
	if err != nil {
		t.Fatalf("OnboardUser error: %v", err)
	}
	if projectID != "runtime-project-123" {
		t.Fatalf("projectID = %q", projectID)
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("method = %q", gotMethod)
	}
	if gotPath != "/v1internal:onboardUser" {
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
	if gotBody["tierId"] != "standard-tier" {
		t.Fatalf("body.tierId = %#v", gotBody["tierId"])
	}
	meta, ok := gotBody["metadata"].(map[string]any)
	if !ok {
		t.Fatalf("body.metadata = %#v", gotBody["metadata"])
	}
	if meta["ide_type"] != StartupIdeType {
		t.Fatalf("metadata.ide_type = %#v", meta["ide_type"])
	}
	if meta["ide_version"] != CurrentStartupIDEVersion() {
		t.Fatalf("metadata.ide_version = %#v", meta["ide_version"])
	}
	if meta["ide_name"] != StartupIDEName {
		t.Fatalf("metadata.ide_name = %#v", meta["ide_name"])
	}
	if meta["platform"] != CurrentStartupPlatform() {
		t.Fatalf("metadata.platform = %#v", meta["platform"])
	}
}
