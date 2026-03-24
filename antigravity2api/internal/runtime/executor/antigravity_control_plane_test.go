package executor

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	agauth "github.com/router-for-me/antigravity2api/internal/auth/antigravity"
	"github.com/router-for-me/antigravity2api/internal/config"
	cliproxyauth "github.com/router-for-me/antigravity2api/sdk/cliproxy/auth"
	cliproxyexecutor "github.com/router-for-me/antigravity2api/sdk/cliproxy/executor"
)

func TestBuildAntigravityPlanInfo_FreeTierDefaults(t *testing.T) {
	snapshot := &antigravityStartupSnapshot{
		UserTierID:      "free-tier",
		CurrentTierID:   "free-tier",
		CurrentTierName: "Antigravity",
	}

	plan := buildAntigravityPlanInfo(snapshot)

	if got := intValue(plan["maxNumPremiumChatMessages"]); got != 50 {
		t.Fatalf("expected free tier premium chat cap 50, got %d", got)
	}
	if got := intValue(plan["monthlyPromptCredits"]); got != 500 {
		t.Fatalf("expected free tier prompt credits 500, got %d", got)
	}
	if got, _ := plan["allowPremiumCommandModels"].(bool); got {
		t.Fatalf("expected free tier premium command models disabled")
	}
}

func TestBuildAntigravityPlanInfo_StandardTierEnablesPremiumFeatures(t *testing.T) {
	snapshot := &antigravityStartupSnapshot{
		UserTierID:      "standard-tier",
		CurrentTierID:   "standard-tier",
		CurrentTierName: "Antigravity Standard",
	}

	plan := buildAntigravityPlanInfo(snapshot)

	if got := intValue(plan["maxNumPremiumChatMessages"]); got != 500 {
		t.Fatalf("expected standard tier premium chat cap 500, got %d", got)
	}
	if got := intValue(plan["monthlyPromptCredits"]); got != 2500 {
		t.Fatalf("expected standard tier prompt credits 2500, got %d", got)
	}
	if got, _ := plan["allowPremiumCommandModels"].(bool); !got {
		t.Fatalf("expected standard tier premium command models enabled")
	}
}

func TestBuildAntigravityUnleashContext_UsesStableFields(t *testing.T) {
	auth := &cliproxyauth.Auth{Metadata: map[string]any{
		"unleash_load_score": int64(42),
		"unleash_country":    "US",
		"unleash_continent":  "NA",
		"unleash_time_zone":  "America/Los_Angeles",
		"ide_version":        "9.9.9",
		"platform":           "LINUX_AMD64",
	}}
	snapshot := &antigravityStartupSnapshot{RegionCode: "US", DisableTelemetry: true}

	raw := buildAntigravityUnleashContext(snapshot, auth, "token-123")
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("unmarshal unleash context: %v", err)
	}

	if payload["country"] != "US" {
		t.Fatalf("expected country US, got %v", payload["country"])
	}
	if payload["loadScore"] != float64(42) {
		t.Fatalf("expected loadScore 42, got %v", payload["loadScore"])
	}
	if payload["continent"] != "NA" {
		t.Fatalf("expected continent NA, got %v", payload["continent"])
	}
	if payload["timeZone"] != "America/Los_Angeles" {
		t.Fatalf("expected America/Los_Angeles, got %v", payload["timeZone"])
	}
	if payload["userId"] != "token-123" {
		t.Fatalf("expected userId token-123, got %v", payload["userId"])
	}
	if _, ok := payload["sessionId"].(string); !ok {
		t.Fatalf("expected sessionId string")
	}
	properties, ok := payload["properties"].(map[string]any)
	if !ok {
		t.Fatalf("expected properties object")
	}
	if properties["disableTelemetry"] != "true" {
		t.Fatalf("expected disableTelemetry=true, got %v", properties["disableTelemetry"])
	}
	if properties["ideVersion"] != "9.9.9" {
		t.Fatalf("expected ideVersion=9.9.9, got %v", properties["ideVersion"])
	}
}

func TestAntigravityFullMetadata_IgnoresStaleVersionAndUserAgentOverrides(t *testing.T) {
	auth := &cliproxyauth.Auth{Metadata: map[string]any{
		"antigravity_session_id": "sess-1",
		"device_fingerprint":     "fp-1",
		"user_agent":             "antigravity/9.9.9 linux/amd64",
		"metadata_version":       "1.107.0",
	}}

	meta := antigravityFullMetadata(auth)
	if got := meta["ide_version"]; got != agauth.CurrentCoreMetadataVersion() {
		t.Fatalf("ide_version = %#v, want %q", got, agauth.CurrentCoreMetadataVersion())
	}
	if got := meta["user_agent"]; got != "antigravity" {
		t.Fatalf("user_agent = %#v, want antigravity", got)
	}
	if got := meta["session_id"]; got != "sess-1" {
		t.Fatalf("session_id = %#v", got)
	}
	if got := meta["device_fingerprint"]; got != "fp-1" {
		t.Fatalf("device_fingerprint = %#v", got)
	}
}

func TestBuildAntigravityMetricsPayload_ConversationOfferedForCurrentLive(t *testing.T) {
	auth := &cliproxyauth.Auth{Metadata: map[string]any{}}
	payload := buildAntigravityMetricsPayload(auth, "proj-1", "trace-1", []byte(`{
		"model":"gemini-2.5-pro",
		"requestId":"req-1",
		"requestType":"agent",
		"request":{"sessionId":"session-1","tools":[{"name":"tool"}]}
	}`), false, 1500*time.Millisecond)

	if payload == nil {
		t.Fatalf("expected metrics payload")
	}
	if got := payload["project"]; got != "proj-1" {
		t.Fatalf("project = %#v", got)
	}
	if got, _ := payload["requestId"].(string); got == "" || got == "req-1" {
		t.Fatalf("requestId = %#v", payload["requestId"])
	}
	metrics, ok := payload["metrics"].([]map[string]any)
	if !ok || len(metrics) != 1 {
		t.Fatalf("metrics = %#v", payload["metrics"])
	}
	offered, ok := metrics[0]["conversationOffered"].(map[string]any)
	if !ok {
		t.Fatalf("expected conversationOffered payload, got %v", metrics[0])
	}
	if offered["traceId"] != "trace-1" {
		t.Fatalf("expected traceId trace-1, got %v", offered["traceId"])
	}
	if offered["status"] != "ACTION_STATUS_NO_ERROR" {
		t.Fatalf("status = %#v", offered["status"])
	}
	if offered["initiationMethod"] != "AGENT" {
		t.Fatalf("initiationMethod = %#v", offered["initiationMethod"])
	}
	if offered["isAgentic"] != true {
		t.Fatalf("isAgentic = %#v", offered["isAgentic"])
	}
	latency, ok := offered["streamingLatency"].(map[string]any)
	if !ok {
		t.Fatalf("streamingLatency = %#v", offered["streamingLatency"])
	}
	if latency["firstMessageLatency"] != "1.5s" || latency["totalLatency"] != "1.5s" {
		t.Fatalf("streamingLatency = %#v", latency)
	}
}

func TestBuildAntigravityMetricsPayload_ConversationOfferedForCheckpoint(t *testing.T) {
	auth := &cliproxyauth.Auth{Metadata: map[string]any{}}
	payload := buildAntigravityMetricsPayload(auth, "proj-1", "trace-1", []byte(`{
		"model":"gemini-2.5-pro",
		"requestId":"req-1",
		"requestType":"checkpoint",
		"request":{"sessionId":"session-1"}
	}`), false, 500*time.Millisecond)

	if payload == nil {
		t.Fatalf("expected metrics payload")
	}
	if got := payload["project"]; got != "proj-1" {
		t.Fatalf("project = %#v", got)
	}
	if got, _ := payload["requestId"].(string); got == "" || got == "req-1" {
		t.Fatalf("requestId = %#v", payload["requestId"])
	}
	metrics, ok := payload["metrics"].([]map[string]any)
	if !ok || len(metrics) != 1 {
		t.Fatalf("metrics = %#v", payload["metrics"])
	}
	if got, ok := metrics[0]["conversationOffered"].(map[string]any); !ok || got["traceId"] != "trace-1" {
		t.Fatalf("conversationOffered = %#v", metrics[0]["conversationOffered"])
	}
	if _, exists := metrics[0]["inlineCompletionOffered"]; exists {
		t.Fatalf("unexpected inlineCompletionOffered on checkpoint path: %#v", metrics[0]["inlineCompletionOffered"])
	}
}

func TestResolveAntigravityTelemetryMode_DefaultsToNoneForMainChainOnly(t *testing.T) {
	if got := resolveAntigravityTelemetryMode(nil); got != "none" {
		t.Fatalf("mode(nil) = %q", got)
	}
	if got := resolveAntigravityTelemetryMode(&cliproxyauth.Auth{}); got != "none" {
		t.Fatalf("mode(empty) = %q", got)
	}
	if got := resolveAntigravityTelemetryMode(&cliproxyauth.Auth{Metadata: map[string]any{"main_chain_only": false}}); got != "minimal" {
		t.Fatalf("mode(main_chain_only=false) = %q", got)
	}
}

func TestFetchAntigravityCorePOST_RecordCodeAssistMetrics_RuntimeShape(t *testing.T) {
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
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer upstream.Close()

	auth := &cliproxyauth.Auth{
		ID:       "auth-record-metrics-test",
		Provider: "antigravity",
		Metadata: map[string]any{
			"base_url":         upstream.URL,
			"project_id":       "runtime-project-123",
			"metadata_version": "1.107.0",
		},
	}

	payload := map[string]any{
		"project":   "runtime-project-123",
		"metadata":  map[string]any{"ideType": "ANTIGRAVITY"},
		"requestId": "req-1",
		"metrics": []map[string]any{
			{
				"timestamp":           time.Now().UTC().Format(time.RFC3339Nano),
				"conversationOffered": map[string]any{"traceId": "trace-1", "status": "ACTION_STATUS_NO_ERROR"},
			},
		},
	}
	body, err := fetchAntigravityCorePOST(context.Background(), upstream.Client(), auth, "live-token", &config.Config{}, antigravityRecordCodeAssistMetricsPath, "runtime-project-123", payload)
	if err != nil {
		t.Fatalf("fetchAntigravityCorePOST error: %v", err)
	}
	if string(body) != `{"ok":true}` {
		t.Fatalf("body = %s", string(body))
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("method = %q", gotMethod)
	}
	if gotPath != "/v1internal:recordCodeAssistMetrics" {
		t.Fatalf("path = %q", gotPath)
	}
	if got := gotHeader.Get("Authorization"); got != "Bearer live-token" {
		t.Fatalf("authorization = %q", got)
	}
	if got := gotHeader.Get("Content-Type"); got != "application/json" {
		t.Fatalf("content-type = %q", got)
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
	if gotBody["requestId"] != "req-1" {
		t.Fatalf("requestId body = %#v", gotBody["requestId"])
	}
	metrics, ok := gotBody["metrics"].([]any)
	if !ok || len(metrics) != 1 {
		t.Fatalf("metrics = %#v", gotBody["metrics"])
	}
	first, ok := metrics[0].(map[string]any)
	if !ok {
		t.Fatalf("metrics[0] = %#v", metrics[0])
	}
	if _, ok := first["conversationOffered"].(map[string]any); !ok {
		t.Fatalf("conversationOffered = %#v", first["conversationOffered"])
	}
}

func TestNormalizeAntigravityRequestType(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"1", "agent"},
		{"chat", "agent"},
		{"2", "context_check"},
		{"context-check", "context_check"},
		{"3", "agent"},
		{"4", "command"},
		{"5", "agent"},
		{"6", "eval"},
		{"8", "mquery"},
		{"9", "generate_commit_message"},
		{"generate-commit-message", "generate_commit_message"},
		{"10", "checkpoint"},
		{"11", "fastapply"},
		{"fast_apply", "fastapply"},
		{"tab", "tab"},
		{"tab-jump", "tab_jump"},
		{"image-gen", "image_gen"},
		{"unknown", ""},
	}
	for _, tc := range tests {
		if got := normalizeAntigravityRequestType(tc.in); got != tc.want {
			t.Fatalf("normalizeAntigravityRequestType(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestResolveAntigravityRequestType_PriorityAndFallbacks(t *testing.T) {
	tests := []struct {
		name     string
		req      cliproxyexecutor.Request
		opts     cliproxyexecutor.Options
		model    string
		payload  []byte
		wantType string
	}{
		{
			name:     "req metadata wins",
			req:      cliproxyexecutor.Request{Metadata: map[string]any{antigravityRequestTypeMetadataKey: "plan"}},
			opts:     cliproxyexecutor.Options{Metadata: map[string]any{"requestType": "chat"}},
			model:    "gemini-2.5-pro",
			payload:  []byte(`{"requestType":"command"}`),
			wantType: "agent",
		},
		{
			name:     "opts metadata beats payload",
			req:      cliproxyexecutor.Request{},
			opts:     cliproxyexecutor.Options{Metadata: map[string]any{"request_type": "command"}},
			model:    "gemini-2.5-pro",
			payload:  []byte(`{"requestType":"chat"}`),
			wantType: "command",
		},
		{
			name:     "payload explicit used when metadata absent",
			req:      cliproxyexecutor.Request{},
			opts:     cliproxyexecutor.Options{},
			model:    "gemini-2.5-pro",
			payload:  []byte(`{"request":{"contents":[{"role":"user","parts":[{"text":"hi"}]}]},"requestType":"plan"}`),
			wantType: "agent",
		},
		{
			name:     "tab model fallback",
			req:      cliproxyexecutor.Request{},
			opts:     cliproxyexecutor.Options{},
			model:    "tab_flash_lite_preview",
			payload:  []byte(`{"request":{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}}`),
			wantType: "tab",
		},
		{
			name:     "image fallback",
			req:      cliproxyexecutor.Request{},
			opts:     cliproxyexecutor.Options{},
			model:    "gemini-3-pro-image",
			payload:  []byte(`{"request":{"contents":[{"role":"user","parts":[{"text":"draw"}]}]}}`),
			wantType: "image_gen",
		},
		{
			name:     "tools fallback to agent",
			req:      cliproxyexecutor.Request{},
			opts:     cliproxyexecutor.Options{},
			model:    "gemini-2.5-pro",
			payload:  []byte(`{"request":{"tools":[{"function_declarations":[{"name":"tool_1"}]}]}}`),
			wantType: "agent",
		},
		{
			name:     "functionCall in contents fallback to agent",
			req:      cliproxyexecutor.Request{},
			opts:     cliproxyexecutor.Options{},
			model:    "gemini-2.5-pro",
			payload:  []byte(`{"request":{"contents":[{"role":"model","parts":[{"functionCall":{"name":"tool_1"}}]}]}}`),
			wantType: "agent",
		},
		{
			name:     "default agent fallback",
			req:      cliproxyexecutor.Request{},
			opts:     cliproxyexecutor.Options{},
			model:    "gemini-2.5-pro",
			payload:  []byte(`{"request":{"contents":[{"role":"user","parts":[{"text":"hello"}]}]}}`),
			wantType: "agent",
		},
	}
	for _, tc := range tests {
		if got := resolveAntigravityRequestType(tc.req, tc.opts, tc.model, tc.payload); got != tc.wantType {
			t.Fatalf("%s: resolveAntigravityRequestType(...) = %q, want %q", tc.name, got, tc.wantType)
		}
	}
}

func TestFetchAntigravityAdminControls_RuntimeShape(t *testing.T) {
	var (
		gotMethod string
		gotPath   string
		gotHeader http.Header
	)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.String()
		gotHeader = r.Header.Clone()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"disableTelemetry":true}`)
	}))
	defer upstream.Close()

	auth := &cliproxyauth.Auth{
		ID:       "auth-admin-controls-test",
		Provider: "antigravity",
		Metadata: map[string]any{
			"base_url":         upstream.URL,
			"project_id":       "runtime-project-123",
			"metadata_version": "1.107.0",
		},
	}

	body, err := fetchAntigravityAdminControls(
		context.Background(),
		upstream.Client(),
		auth,
		"live-token",
		&config.Config{},
		"runtime-project-123",
	)
	if err != nil {
		t.Fatalf("fetchAntigravityAdminControls error: %v", err)
	}
	if string(body) != `{"disableTelemetry":true}` {
		t.Fatalf("body = %s", string(body))
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("method = %q", gotMethod)
	}
	if gotPath != "/v1internal:fetchAdminControls" {
		t.Fatalf("path = %q", gotPath)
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
	if got := gotHeader.Get("Content-Type"); got != "application/json" {
		t.Fatalf("content-type = %q", got)
	}
}

func TestFetchAntigravityStartupPOST_FetchUserInfo_RuntimeShape(t *testing.T) {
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
		_, _ = io.WriteString(w, `{"regionCode":"US","userSettings":{"telemetryEnabled":false}}`)
	}))
	defer upstream.Close()

	auth := &cliproxyauth.Auth{
		ID:       "auth-fetch-user-info-test",
		Provider: "antigravity",
		Metadata: map[string]any{
			"base_url":         upstream.URL,
			"project_id":       "runtime-project-123",
			"ide_version":      "9.9.9",
			"platform":         "LINUX_AMD64",
			"metadata_version": "1.107.0",
		},
	}

	body, err := fetchAntigravityStartupPOST(
		context.Background(),
		upstream.Client(),
		auth,
		"live-token",
		&config.Config{},
		antigravityUserInfoPath,
		map[string]any{},
	)
	if err != nil {
		t.Fatalf("fetchAntigravityStartupPOST error: %v", err)
	}
	if string(body) != `{"regionCode":"US","userSettings":{"telemetryEnabled":false}}` {
		t.Fatalf("body = %s", string(body))
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("method = %q", gotMethod)
	}
	if gotPath != "/v1internal:fetchUserInfo" {
		t.Fatalf("path = %q", gotPath)
	}
	if got := gotHeader.Get("Authorization"); got != "Bearer live-token" {
		t.Fatalf("authorization = %q", got)
	}
	if got := gotHeader.Get("Content-Type"); got != "application/json" {
		t.Fatalf("content-type = %q", got)
	}
	if got := gotHeader.Get("User-Agent"); got != agauth.CurrentAPIUserAgent() {
		t.Fatalf("user-agent = %q", got)
	}
	if got := gotHeader.Get("X-Goog-Api-Client"); got != "" {
		t.Fatalf("unexpected X-Goog-Api-Client = %q", got)
	}
	if got := gotHeader.Get("Client-Metadata"); got != "" {
		t.Fatalf("unexpected Client-Metadata = %q", got)
	}
	if got := gotHeader.Get("X-Goog-User-Project"); got != "" {
		t.Fatalf("unexpected X-Goog-User-Project = %q", got)
	}
	if got := gotHeader.Get("x-goog-request-params"); got != "" {
		t.Fatalf("unexpected x-goog-request-params = %q", got)
	}
	if got := gotHeader.Get("x-cloudaicompanion-trace-id"); got != "" {
		t.Fatalf("unexpected x-cloudaicompanion-trace-id = %q", got)
	}
	if len(gotBody) != 0 {
		t.Fatalf("expected empty body, got %#v", gotBody)
	}
}

func TestFetchAntigravityStartupPOST_LoadCodeAssist_RuntimeShape(t *testing.T) {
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

	auth := &cliproxyauth.Auth{
		ID:       "auth-load-code-assist-test",
		Provider: "antigravity",
		Metadata: map[string]any{
			"base_url":         upstream.URL,
			"project_id":       "runtime-project-123",
			"ide_version":      "9.9.9",
			"platform":         "LINUX_AMD64",
			"metadata_version": "1.107.0",
		},
	}

	payload := map[string]any{
		"metadata": map[string]any{
			"ideType": agauth.StartupIdeType,
		},
	}

	body, err := fetchAntigravityStartupPOST(
		context.Background(),
		upstream.Client(),
		auth,
		"live-token",
		&config.Config{},
		antigravityLoadCodeAssistPath,
		payload,
	)
	if err != nil {
		t.Fatalf("fetchAntigravityStartupPOST error: %v", err)
	}
	if string(body) == "" {
		t.Fatal("expected non-empty body")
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
	if got := gotHeader.Get("User-Agent"); got != agauth.CurrentAPIUserAgent() {
		t.Fatalf("user-agent = %q", got)
	}
	if got := gotHeader.Get("X-Goog-Api-Client"); got != "" {
		t.Fatalf("unexpected X-Goog-Api-Client = %q", got)
	}
	if got := gotHeader.Get("Client-Metadata"); got != "" {
		t.Fatalf("unexpected Client-Metadata = %q", got)
	}
	if got := gotHeader.Get("X-Goog-User-Project"); got != "" {
		t.Fatalf("unexpected X-Goog-User-Project = %q", got)
	}
	if got := gotHeader.Get("x-goog-request-params"); got != "" {
		t.Fatalf("unexpected x-goog-request-params = %q", got)
	}
	metadata, ok := gotBody["metadata"].(map[string]any)
	if !ok {
		t.Fatalf("body.metadata = %#v", gotBody["metadata"])
	}
	if metadata["ideType"] != agauth.StartupIdeType {
		t.Fatalf("metadata.ideType = %#v", metadata["ideType"])
	}
}

func TestParseLoadCodeAssistSnapshot_RuntimeFields(t *testing.T) {
	raw := []byte(`{
		"cloudaicompanionProject":"runtime-project-123",
		"currentTier":{"id":"standard-tier","name":"Antigravity Standard"},
		"paidTier":{"id":"paid-tier","name":"Paid"},
		"allowedTiers":[
			{"id":"free-tier","name":"Free","isDefault":false},
			{"id":"standard-tier","name":"Antigravity Standard","isDefault":true}
		]
	}`)

	snapshot := parseLoadCodeAssistSnapshot(raw)
	if snapshot == nil {
		t.Fatal("expected snapshot")
	}
	if snapshot.ProjectID != "runtime-project-123" {
		t.Fatalf("ProjectID = %q", snapshot.ProjectID)
	}
	if snapshot.UserTierID != "paid-tier" {
		t.Fatalf("UserTierID = %q", snapshot.UserTierID)
	}
	if snapshot.CurrentTierID != "standard-tier" {
		t.Fatalf("CurrentTierID = %q", snapshot.CurrentTierID)
	}
	if snapshot.CurrentTierName != "Antigravity Standard" {
		t.Fatalf("CurrentTierName = %q", snapshot.CurrentTierName)
	}
	if snapshot.PaidTierID != "paid-tier" {
		t.Fatalf("PaidTierID = %q", snapshot.PaidTierID)
	}
	if snapshot.PaidTierName != "Paid" {
		t.Fatalf("PaidTierName = %q", snapshot.PaidTierName)
	}
}

func TestBuildAntigravityTrajectoryAnalyticsPayload_RuntimeShapeAndDelta(t *testing.T) {
	clearAntigravityTransientState()
	defer clearAntigravityTransientState()

	auth := &cliproxyauth.Auth{
		ID:       "auth-trajectory-build-test",
		Provider: "antigravity",
		Metadata: map[string]any{
			"device_fingerprint": "11111111-2222-3333-4444-555555555555",
			"user_tier_id":       "paid-tier",
			"region_code":        "US",
			"ide_version":        "9.9.9",
			"platform":           "LINUX_AMD64",
			"locale":             "zh-cn",
			"workspaceUris":      []string{"file:///workspace/demo"},
			"workspaces": []map[string]any{{
				"workspaceFolderAbsoluteUri": "file:///workspace/demo",
			}},
		},
	}
	startedAt := time.Unix(1710000000, 0).UTC()
	payload1 := []byte(`{
		"project":"runtime-project-123",
		"requestId":"agent/1773285969809/traj-1/4",
		"requestType":"agent",
		"model":"claude-opus-4-6-thinking",
		"request":{
			"sessionId":"-3750763034362895579",
			"systemInstruction":{"parts":[{"text":"You are a coding assistant."}]},
			"contents":[{"role":"user","parts":[{"text":"帮我分析这个函数"}]}],
			"generationConfig":{"temperature":0.4,"topP":1},
			"tools":[{"functionDeclarations":[{"name":"read_file"}]}],
			"toolConfig":{"functionCallingConfig":{"mode":"AUTO"}}
		}
	}`)
	first := buildAntigravityTrajectoryAnalyticsPayload(auth, "runtime-project-123", payload1, startedAt, 1500*time.Millisecond)
	if first == nil {
		t.Fatal("expected first trajectory payload")
	}
	if _, ok := first["startStepIndex"]; ok {
		t.Fatalf("unexpected startStepIndex on first export: %#v", first["startStepIndex"])
	}
	if _, ok := first["startGeneratorMetadataIndex"]; ok {
		t.Fatalf("unexpected startGeneratorMetadataIndex on first export: %#v", first["startGeneratorMetadataIndex"])
	}
	topMeta, ok := first["metadata"].(map[string]any)
	if !ok {
		t.Fatalf("metadata = %#v", first["metadata"])
	}
	if topMeta["deviceFingerprint"] != "11111111-2222-3333-4444-555555555555" {
		t.Fatalf("deviceFingerprint = %#v", topMeta["deviceFingerprint"])
	}
	if topMeta["userTierId"] != "paid-tier" {
		t.Fatalf("userTierId = %#v", topMeta["userTierId"])
	}
	if topMeta["regionCode"] != "US" {
		t.Fatalf("regionCode = %#v", topMeta["regionCode"])
	}
	traj, ok := first["trajectory"].(map[string]any)
	if !ok {
		t.Fatalf("trajectory = %#v", first["trajectory"])
	}
	if traj["trajectoryId"] != "traj-1" {
		t.Fatalf("trajectoryId = %#v", traj["trajectoryId"])
	}
	steps, ok := traj["steps"].([]map[string]any)
	if !ok || len(steps) != 1 {
		t.Fatalf("steps = %#v", traj["steps"])
	}
	stepMeta, ok := steps[0]["metadata"].(map[string]any)
	if !ok {
		t.Fatalf("step metadata = %#v", steps[0]["metadata"])
	}
	stepInfo, ok := stepMeta["sourceTrajectoryStepInfo"].(map[string]any)
	if !ok {
		t.Fatalf("sourceTrajectoryStepInfo = %#v", stepMeta["sourceTrajectoryStepInfo"])
	}
	if stepInfo["stepIndex"] != 0 {
		t.Fatalf("first stepIndex = %#v", stepInfo["stepIndex"])
	}
	if stepInfo["metadataIndex"] != 1 {
		t.Fatalf("first metadataIndex = %#v", stepInfo["metadataIndex"])
	}
	gen, ok := traj["generatorMetadata"].([]map[string]any)
	if !ok || len(gen) != 1 {
		t.Fatalf("generatorMetadata = %#v", traj["generatorMetadata"])
	}
	chatModel, ok := gen[0]["chatModel"].(map[string]any)
	if !ok {
		t.Fatalf("chatModel = %#v", gen[0]["chatModel"])
	}
	if chatModel["lastCacheIndex"] != 0 {
		t.Fatalf("lastCacheIndex = %#v", chatModel["lastCacheIndex"])
	}
	chatStart, ok := chatModel["chatStartMetadata"].(map[string]any)
	if !ok {
		t.Fatalf("chatStartMetadata = %#v", chatModel["chatStartMetadata"])
	}
	if _, ok := chatStart["systemPromptCache"].(map[string]any); !ok {
		t.Fatalf("systemPromptCache = %#v", chatStart["systemPromptCache"])
	}
	if _, ok := chatStart["cacheBreakpoints"].([]map[string]any); !ok {
		t.Fatalf("cacheBreakpoints = %#v", chatStart["cacheBreakpoints"])
	}

	payload2 := []byte(`{
		"project":"runtime-project-123",
		"requestId":"agent/1773285977831/traj-1/8",
		"requestType":"agent",
		"model":"claude-opus-4-6-thinking",
		"request":{
			"sessionId":"-3750763034362895579",
			"systemInstruction":{"parts":[{"text":"You are a coding assistant."}]},
			"contents":[{"role":"user","parts":[{"text":"继续"}]}],
			"generationConfig":{"temperature":0.4,"topP":1}
		}
	}`)
	second := buildAntigravityTrajectoryAnalyticsPayload(auth, "runtime-project-123", payload2, startedAt.Add(2*time.Second), 2*time.Second)
	if second == nil {
		t.Fatal("expected second trajectory payload")
	}
	if second["startStepIndex"] != 1 {
		t.Fatalf("startStepIndex = %#v", second["startStepIndex"])
	}
	if second["startGeneratorMetadataIndex"] != 2 {
		t.Fatalf("startGeneratorMetadataIndex = %#v", second["startGeneratorMetadataIndex"])
	}
	secondTraj, ok := second["trajectory"].(map[string]any)
	if !ok {
		t.Fatalf("second trajectory = %#v", second["trajectory"])
	}
	executorMetas, ok := secondTraj["executorMetadatas"].([]map[string]any)
	if !ok || len(executorMetas) != 2 {
		t.Fatalf("executorMetadatas = %#v", secondTraj["executorMetadatas"])
	}
	secondSteps, ok := secondTraj["steps"].([]map[string]any)
	if !ok || len(secondSteps) != 1 {
		t.Fatalf("second steps = %#v", secondTraj["steps"])
	}
	secondStepMeta, ok := secondSteps[0]["metadata"].(map[string]any)
	if !ok {
		t.Fatalf("second step metadata = %#v", secondSteps[0]["metadata"])
	}
	secondStepInfo, ok := secondStepMeta["sourceTrajectoryStepInfo"].(map[string]any)
	if !ok {
		t.Fatalf("second sourceTrajectoryStepInfo = %#v", secondStepMeta["sourceTrajectoryStepInfo"])
	}
	if secondStepInfo["stepIndex"] != 1 {
		t.Fatalf("second stepIndex = %#v", secondStepInfo["stepIndex"])
	}
	if secondStepInfo["metadataIndex"] != 2 {
		t.Fatalf("second metadataIndex = %#v", secondStepInfo["metadataIndex"])
	}
	secondGen, ok := secondTraj["generatorMetadata"].([]map[string]any)
	if !ok || len(secondGen) != 1 {
		t.Fatalf("second generatorMetadata = %#v", secondTraj["generatorMetadata"])
	}
	secondChatModel, ok := secondGen[0]["chatModel"].(map[string]any)
	if !ok {
		t.Fatalf("second chatModel = %#v", secondGen[0]["chatModel"])
	}
	secondChatStart, ok := secondChatModel["chatStartMetadata"].(map[string]any)
	if !ok {
		t.Fatalf("second chatStartMetadata = %#v", secondChatModel["chatStartMetadata"])
	}
	if secondChatStart["timeSinceLastInvocation"] != "2s" {
		t.Fatalf("timeSinceLastInvocation = %#v", secondChatStart["timeSinceLastInvocation"])
	}
}

func TestRecordAntigravityTrajectoryAnalyticsAsync_RuntimeShape(t *testing.T) {
	clearAntigravityTransientState()
	defer clearAntigravityTransientState()

	type captured struct {
		method string
		path   string
		header http.Header
		body   map[string]any
	}
	ch := make(chan captured, 1)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		_ = r.Body.Close()
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("unmarshal body: %v; raw=%s", err, string(raw))
		}
		ch <- captured{
			method: r.Method,
			path:   r.URL.String(),
			header: r.Header.Clone(),
			body:   body,
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{}`)
	}))
	defer upstream.Close()

	auth := &cliproxyauth.Auth{
		ID:       "auth-trajectory-runtime-test",
		Provider: "antigravity",
		Metadata: map[string]any{
			"base_url":           upstream.URL,
			"project_id":         "runtime-project-123",
			"device_fingerprint": "11111111-2222-3333-4444-555555555555",
			"user_tier_id":       "paid-tier",
			"region_code":        "US",
			"ide_version":        "9.9.9",
			"platform":           "LINUX_AMD64",
			"locale":             "zh-cn",
		},
	}

	requestPayload := []byte(`{
		"project":"runtime-project-123",
		"requestId":"agent/1773285969809/traj-runtime/4",
		"requestType":"agent",
		"model":"claude-opus-4-6-thinking",
		"request":{
			"sessionId":"-3750763034362895579",
			"systemInstruction":{"parts":[{"text":"You are a coding assistant."}]},
			"contents":[{"role":"user","parts":[{"text":"帮我写测试"}]}],
			"generationConfig":{"temperature":0.4,"topP":1}
		}
	}`)

	recordAntigravityTrajectoryAnalyticsAsync(upstream.Client(), auth, "live-token", &config.Config{}, "runtime-project-123", requestPayload, time.Unix(1710000100, 0).UTC(), 1500*time.Millisecond)

	select {
	case got := <-ch:
		if got.method != http.MethodPost {
			t.Fatalf("method = %q", got.method)
		}
		if got.path != "/v1internal:recordTrajectoryAnalytics" {
			t.Fatalf("path = %q", got.path)
		}
		if authz := got.header.Get("Authorization"); authz != "Bearer live-token" {
			t.Fatalf("authorization = %q", authz)
		}
		if got.header.Get("X-Goog-User-Project") != "" {
			t.Fatalf("unexpected X-Goog-User-Project = %q", got.header.Get("X-Goog-User-Project"))
		}
		if got.header.Get("x-goog-request-params") != "" {
			t.Fatalf("unexpected x-goog-request-params = %q", got.header.Get("x-goog-request-params"))
		}
		if _, exists := got.body["project"]; exists {
			t.Fatalf("unexpected project field in trajectory payload: %#v", got.body["project"])
		}
		if _, exists := got.body["startStepIndex"]; exists {
			t.Fatalf("unexpected startStepIndex on first runtime export: %#v", got.body["startStepIndex"])
		}
		if _, ok := got.body["metadata"].(map[string]any); !ok {
			t.Fatalf("metadata = %#v", got.body["metadata"])
		}
		traj, ok := got.body["trajectory"].(map[string]any)
		if !ok {
			t.Fatalf("trajectory = %#v", got.body["trajectory"])
		}
		if traj["trajectoryId"] != "traj-runtime" {
			t.Fatalf("trajectoryId = %#v", traj["trajectoryId"])
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for trajectory analytics request")
	}
}

func intValue(v any) int {
	switch value := v.(type) {
	case int:
		return value
	case int32:
		return int(value)
	case int64:
		return int(value)
	case float64:
		return int(value)
	default:
		return 0
	}
}
