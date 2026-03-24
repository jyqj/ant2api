package antigravity

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStableSessionIDFromDeviceFingerprint_Deterministic(t *testing.T) {
	fp := "11111111-2222-3333-4444-555555555555"
	first := StableSessionIDFromDeviceFingerprint(fp)
	second := StableSessionIDFromDeviceFingerprint(fp)
	if first == "" {
		t.Fatal("expected non-empty session id")
	}
	if first != second {
		t.Fatalf("session ids differ: %q vs %q", first, second)
	}
}

func TestBootstrapAccountState_LoadCodeAssistBootstrap(t *testing.T) {
	var gotPaths []string

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPaths = append(gotPaths, r.URL.String())
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		_ = r.Body.Close()
		if r.URL.Path == "/v1internal:loadCodeAssist" {
			var body map[string]any
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Fatalf("unmarshal body: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"cloudaicompanionProject":"runtime-project-123","currentTier":{"id":"standard-tier","name":"Antigravity Standard"},"paidTier":{"id":"paid-tier","name":"Paid"}}`)
			return
		}
		t.Fatalf("unexpected path: %s", r.URL.Path)
	}))
	defer upstream.Close()

	client := &http.Client{Transport: &rewriteTransport{target: upstream, base: http.DefaultTransport}}
	auth := &AntigravityAuth{httpClient: client}

	state, err := auth.BootstrapAccountState(context.Background(), "live-token", nil)
	if err != nil {
		t.Fatalf("BootstrapAccountState error: %v", err)
	}
	if state == nil {
		t.Fatal("expected bootstrap state")
	}
	if state.ProjectID != "runtime-project-123" {
		t.Fatalf("ProjectID = %q", state.ProjectID)
	}
	if state.UserTierID != "paid-tier" {
		t.Fatalf("UserTierID = %q", state.UserTierID)
	}
	if state.DeviceFingerprint == "" {
		t.Fatal("expected device fingerprint")
	}
	if state.SessionID != StableSessionIDFromDeviceFingerprint(state.DeviceFingerprint) {
		t.Fatalf("SessionID = %q, want stable hash of %q", state.SessionID, state.DeviceFingerprint)
	}
	if len(gotPaths) != 1 || gotPaths[0] != "/v1internal:loadCodeAssist" {
		t.Fatalf("paths = %#v", gotPaths)
	}
}

func TestBootstrapAccountState_OnboardFallback(t *testing.T) {
	var gotPaths []string

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPaths = append(gotPaths, r.URL.String())
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		_ = r.Body.Close()
		switch r.URL.Path {
		case "/v1internal:loadCodeAssist":
			var body map[string]any
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Fatalf("unmarshal body: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"currentTier":{"id":"standard-tier","name":"Antigravity Standard"}}`)
		case "/v1internal:onboardUser":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"done":true,"response":{"cloudaicompanionProject":{"id":"runtime-project-456"}}}`)
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer upstream.Close()

	client := &http.Client{Transport: &rewriteTransport{target: upstream, base: http.DefaultTransport}}
	auth := &AntigravityAuth{httpClient: client}

	state, err := auth.BootstrapAccountState(context.Background(), "live-token", nil)
	if err != nil {
		t.Fatalf("BootstrapAccountState error: %v", err)
	}
	if state == nil {
		t.Fatal("expected bootstrap state")
	}
	if state.ProjectID != "runtime-project-456" {
		t.Fatalf("ProjectID = %q", state.ProjectID)
	}
	if state.UserTierID != "standard-tier" {
		t.Fatalf("UserTierID = %q", state.UserTierID)
	}
	if len(gotPaths) != 2 || gotPaths[0] != "/v1internal:loadCodeAssist" || gotPaths[1] != "/v1internal:onboardUser" {
		t.Fatalf("paths = %#v", gotPaths)
	}
}

func TestBootstrapAccountState_RequiresProjectID(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1internal:loadCodeAssist":
			_, _ = io.WriteString(w, `{"currentTier":{"id":"standard-tier","name":"Antigravity Standard"}}`)
		case "/v1internal:onboardUser":
			_, _ = io.WriteString(w, `{"done":true,"response":{}}`)
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer upstream.Close()

	client := &http.Client{Transport: &rewriteTransport{target: upstream, base: http.DefaultTransport}}
	auth := &AntigravityAuth{httpClient: client}

	state, err := auth.BootstrapAccountState(context.Background(), "live-token", nil)
	if err == nil {
		t.Fatalf("expected bootstrap pending error, got state %#v", state)
	}
	if state == nil {
		t.Fatal("expected partial bootstrap state on error")
	}
	if state.DeviceFingerprint == "" || state.SessionID == "" {
		t.Fatalf("expected device/session even on bootstrap failure: %#v", state)
	}
	metadata := map[string]any{}
	ApplyBootstrapMetadata(metadata, state, err)
	if !IsBootstrapPending(metadata) {
		t.Fatalf("expected bootstrap pending metadata, got %#v", metadata)
	}
}

func TestBootstrapAccountState_UsesLoadCodeAssistValidationMessage(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1internal:loadCodeAssist":
			_, _ = io.WriteString(w, `{
				"allowedTiers":[{"id":"standard-tier","isDefault":true}],
				"ineligibleTiers":[{"reasonCode":"VALIDATION_REQUIRED","validationErrorMessage":"Verify your account to continue."}]
			}`)
		case "/v1internal:onboardUser":
			_, _ = io.WriteString(w, `{"done":true,"response":{}}`)
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer upstream.Close()

	client := &http.Client{Transport: &rewriteTransport{target: upstream, base: http.DefaultTransport}}
	auth := &AntigravityAuth{httpClient: client}

	state, err := auth.BootstrapAccountState(context.Background(), "live-token", nil)
	if err == nil {
		t.Fatalf("expected bootstrap error, got state %#v", state)
	}
	metadata := map[string]any{}
	ApplyBootstrapMetadata(metadata, state, err)
	if got := BootstrapStatusMessage(metadata); got != "Verify your account to continue." {
		t.Fatalf("BootstrapStatusMessage = %q", got)
	}
}
