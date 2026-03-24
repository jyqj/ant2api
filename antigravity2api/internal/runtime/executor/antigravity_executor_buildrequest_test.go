package executor

import (
	"context"
	"encoding/json"
	"io"
	"regexp"
	"testing"

	agauth "github.com/router-for-me/antigravity2api/internal/auth/antigravity"
	cliproxyauth "github.com/router-for-me/antigravity2api/sdk/cliproxy/auth"
	cliproxyexecutor "github.com/router-for-me/antigravity2api/sdk/cliproxy/executor"
	"github.com/tidwall/gjson"
)

func TestAntigravityBuildRequest_SanitizesGeminiToolSchema(t *testing.T) {
	body := buildRequestBodyFromPayload(t, "gemini-2.5-pro")

	decl := extractFirstFunctionDeclaration(t, body)
	if _, ok := decl["parametersJsonSchema"]; ok {
		t.Fatalf("parametersJsonSchema should be renamed to parameters")
	}

	params, ok := decl["parameters"].(map[string]any)
	if !ok {
		t.Fatalf("parameters missing or invalid type")
	}
	assertSchemaSanitizedAndPropertyPreserved(t, params)
}

func TestAntigravityBuildRequest_SanitizesAntigravityToolSchema(t *testing.T) {
	body := buildRequestBodyFromPayload(t, "claude-opus-4-6")

	decl := extractFirstFunctionDeclaration(t, body)
	params, ok := decl["parameters"].(map[string]any)
	if !ok {
		t.Fatalf("parameters missing or invalid type")
	}
	assertSchemaSanitizedAndPropertyPreserved(t, params)
}

func TestAntigravityBuildRequest_RuntimeShape_GenerateContent(t *testing.T) {
	executor := &AntigravityExecutor{}
	auth := &cliproxyauth.Auth{
		ID:       "auth-antigravity-runtime-test",
		Provider: "antigravity",
		Metadata: map[string]any{
			"project_id":         "runtime-project-123",
			"device_fingerprint": "11111111-2222-3333-4444-555555555555",
			"metadata_version":   "1.20.5",
			"platform":           "darwin",
			"arch":               "arm64",
		},
	}

	payload := []byte(`{
		"request": {
			"contents": [
				{"role":"user","parts":[{"text":"Reply with OK only."}]}
			],
			"generationConfig": {"temperature": 0.2, "maxOutputTokens": 256},
			"safetySettings": [{"category":"HARM_CATEGORY_HATE_SPEECH","threshold":"BLOCK_NONE"}]
		}
	}`)

	httpReq, reqType, finalPayload, err := executor.buildRequest(
		context.Background(),
		auth,
		cliproxyexecutor.Request{},
		cliproxyexecutor.Options{},
		"test-access-token",
		"gemini-2.5-pro",
		payload,
		false,
		"",
		"https://example.com",
	)
	if err != nil {
		t.Fatalf("buildRequest error: %v", err)
	}
	if reqType != "agent" {
		t.Fatalf("reqType = %q, want agent", reqType)
	}
	if got := httpReq.URL.String(); got != "https://example.com/v1internal:generateContent" {
		t.Fatalf("request url = %q", got)
	}
	if got := httpReq.Header.Get("Content-Type"); got != "application/json" {
		t.Fatalf("content-type = %q", got)
	}
	if got := httpReq.Header.Get("Authorization"); got != "Bearer test-access-token" {
		t.Fatalf("authorization = %q", got)
	}
	if got := httpReq.Header.Get("X-Goog-User-Project"); got != "" {
		t.Fatalf("unexpected X-Goog-User-Project = %q", got)
	}
	if got := httpReq.Header.Get("x-goog-request-params"); got != "" {
		t.Fatalf("unexpected x-goog-request-params = %q", got)
	}
	if got := httpReq.Header.Get("x-cloudaicompanion-trace-id"); got != "" {
		t.Fatalf("unexpected x-cloudaicompanion-trace-id = %q", got)
	}
	if got := httpReq.Header.Get("X-Goog-Api-Client"); got != "" {
		t.Fatalf("unexpected X-Goog-Api-Client = %q", got)
	}
	if got := httpReq.Header.Get("User-Agent"); got != "antigravity/1.20.5 darwin/arm64" {
		t.Fatalf("user-agent = %q", got)
	}

	var body map[string]any
	if err := json.Unmarshal(finalPayload, &body); err != nil {
		t.Fatalf("unmarshal final payload error: %v", err)
	}
	if got, _ := body["model"].(string); got != "gemini-2.5-pro" {
		t.Fatalf("model = %q", got)
	}
	if got, _ := body["userAgent"].(string); got != "antigravity" {
		t.Fatalf("userAgent = %q", got)
	}
	if got, _ := body["requestType"].(string); got != "agent" {
		t.Fatalf("requestType = %q", got)
	}
	if got, _ := body["project"].(string); got != "runtime-project-123" {
		t.Fatalf("project = %q", got)
	}
	if _, exists := body["userPromptId"]; exists {
		t.Fatalf("unexpected userPromptId = %#v", body["userPromptId"])
	}
	if _, exists := body["enabledCreditTypes"]; exists {
		t.Fatalf("unexpected enabledCreditTypes = %#v", body["enabledCreditTypes"])
	}
	if got, _ := body["requestId"].(string); got == "" {
		t.Fatal("missing requestId")
	} else if matched, _ := regexp.MatchString(`^agent/[0-9]+/[0-9a-f-]+/[0-9]+$`, got); !matched {
		t.Fatalf("requestId = %q, want agent/<epoch>/<trajectory>/<step>", got)
	}
	request, ok := body["request"].(map[string]any)
	if !ok {
		t.Fatalf("request missing or invalid type: %#v", body["request"])
	}
	if got, _ := request["sessionId"].(string); got == "" {
		t.Fatal("missing request.sessionId")
	}
	if _, exists := request["model"]; exists {
		t.Fatalf("unexpected request.model = %#v", request["model"])
	}
	if _, exists := request["safetySettings"]; exists {
		t.Fatalf("unexpected request.safetySettings = %#v", request["safetySettings"])
	}
	if got := gjson.GetBytes(finalPayload, "request.generationConfig.maxOutputTokens").Int(); got != 256 {
		t.Fatalf("request.generationConfig.maxOutputTokens = %d", got)
	}
	contents, ok := request["contents"].([]any)
	if !ok || len(contents) != 1 {
		t.Fatalf("request.contents = %#v", request["contents"])
	}
	if _, exists := body["cacheRequestOptions"]; exists {
		t.Fatalf("unexpected cacheRequestOptions = %#v", body["cacheRequestOptions"])
	}
}

func TestResolveUserAgent_IgnoresStaleMetadataProfile(t *testing.T) {
	auth := &cliproxyauth.Auth{
		Metadata: map[string]any{
			"user_agent":       "antigravity/9.9.9 linux/amd64",
			"ide_version":      "9.9.9",
			"metadata_version": "1.107.0",
			"platform":         "LINUX_AMD64",
			"os":               "linux",
			"hardware":         "amd64",
		},
	}

	if got := resolveUserAgent(auth); got != agauth.CurrentAPIUserAgent() {
		t.Fatalf("resolveUserAgent() = %q, want %q", got, agauth.CurrentAPIUserAgent())
	}
}

func TestAntigravityBuildRequest_RuntimeShape_StreamGenerateContentAltSSE(t *testing.T) {
	executor := &AntigravityExecutor{}
	auth := &cliproxyauth.Auth{
		ID:       "auth-antigravity-runtime-stream-test",
		Provider: "antigravity",
		Metadata: map[string]any{
			"project_id":         "runtime-project-123",
			"device_fingerprint": "11111111-2222-3333-4444-555555555555",
		},
	}
	payload := []byte(`{"request":{"contents":[{"role":"user","parts":[{"text":"stream this"}]}]}}`)

	httpReq, reqType, finalPayload, err := executor.buildRequest(
		context.Background(),
		auth,
		cliproxyexecutor.Request{},
		cliproxyexecutor.Options{},
		"test-access-token",
		"gemini-2.5-pro",
		payload,
		true,
		"",
		"https://example.com",
	)
	if err != nil {
		t.Fatalf("buildRequest error: %v", err)
	}
	if reqType != "agent" {
		t.Fatalf("reqType = %q, want agent", reqType)
	}
	if got := httpReq.URL.String(); got != "https://example.com/v1internal:streamGenerateContent?alt=sse" {
		t.Fatalf("request url = %q", got)
	}
	if httpReq.ContentLength != -1 {
		t.Fatalf("contentLength = %d, want -1 for chunked stream body", httpReq.ContentLength)
	}
	if len(httpReq.TransferEncoding) != 1 || httpReq.TransferEncoding[0] != "chunked" {
		t.Fatalf("transferEncoding = %#v", httpReq.TransferEncoding)
	}

	var body map[string]any
	if err := json.Unmarshal(finalPayload, &body); err != nil {
		t.Fatalf("unmarshal final payload error: %v", err)
	}
	rid, _ := body["requestId"].(string)
	if rid == "" {
		t.Fatal("missing requestId")
	}
	matched, _ := regexp.MatchString(`^agent/[0-9]+/[0-9a-f-]+/[0-9]+$`, rid)
	if !matched {
		t.Fatalf("requestId = %q, want agent/<epoch>/<trajectory>/<step>", rid)
	}
}

func TestAntigravityBuildRequest_DoesNotInjectPromptCacheFields(t *testing.T) {
	executor := &AntigravityExecutor{}
	auth := &cliproxyauth.Auth{
		Metadata: map[string]any{
			"project_id":         "runtime-project-123",
			"device_fingerprint": "11111111-2222-3333-4444-555555555555",
		},
	}

	payload := []byte(`{
		"request": {
			"contents": [
				{"role":"user","parts":[{"text":"first"}]},
				{"role":"model","parts":[{"text":"one"}]},
				{"role":"user","parts":[{"text":"second"}]},
				{"role":"model","parts":[{"text":"two"}]},
				{"role":"user","parts":[{"text":"third"}]}
			]
		}
	}`)

	_, _, finalPayload, err := executor.buildRequest(
		context.Background(),
		auth,
		cliproxyexecutor.Request{},
		cliproxyexecutor.Options{},
		"test-access-token",
		"gemini-2.5-pro",
		payload,
		false,
		"",
		"https://example.com",
	)
	if err != nil {
		t.Fatalf("buildRequest error: %v", err)
	}

	var body map[string]any
	if err := json.Unmarshal(finalPayload, &body); err != nil {
		t.Fatalf("unmarshal final payload error: %v", err)
	}

	if _, exists := body["cacheRequestOptions"]; exists {
		t.Fatalf("unexpected cacheRequestOptions = %#v", body["cacheRequestOptions"])
	}
}

func TestAntigravityBuildRequest_TrajectoryReferenceUsesFourSegmentRequestID(t *testing.T) {
	executor := &AntigravityExecutor{}
	auth := &cliproxyauth.Auth{
		Metadata: map[string]any{
			"project_id":         "runtime-project-123",
			"device_fingerprint": "11111111-2222-3333-4444-555555555555",
		},
	}

	payload := []byte(`{
		"request": {
			"trajectoryReference": {
				"trajectoryId": "traj-123",
				"stepIndex": 7
			},
			"contents": [
				{"role":"user","parts":[{"text":"continue"}]}
			]
		}
	}`)

	_, _, finalPayload, err := executor.buildRequest(
		context.Background(),
		auth,
		cliproxyexecutor.Request{},
		cliproxyexecutor.Options{},
		"test-access-token",
		"gemini-2.5-pro",
		payload,
		false,
		"",
		"https://example.com",
	)
	if err != nil {
		t.Fatalf("buildRequest error: %v", err)
	}

	var body map[string]any
	if err := json.Unmarshal(finalPayload, &body); err != nil {
		t.Fatalf("unmarshal final payload error: %v", err)
	}
	rid, _ := body["requestId"].(string)
	matched, _ := regexp.MatchString(`^agent/[0-9]+/traj-123/7$`, rid)
	if !matched {
		t.Fatalf("requestId = %q, want agent/<epoch>/traj-123/7", rid)
	}
}

func TestAntigravityBuildRequest_ExecutionSessionScopesTrajectoryLifecycle(t *testing.T) {
	executor := &AntigravityExecutor{}
	auth := &cliproxyauth.Auth{
		Metadata: map[string]any{
			"project_id":         "runtime-project-123",
			"device_fingerprint": "11111111-2222-3333-4444-555555555555",
		},
	}
	payload := []byte(`{
		"request": {
			"contents": [
				{"role":"user","parts":[{"text":"continue"}]}
			]
		}
	}`)
	payloadSecond := []byte(`{
		"request": {
			"contents": [
				{"role":"user","parts":[{"text":"hello"}]},
				{"role":"model","parts":[{"text":"ok"}]},
				{"role":"user","parts":[{"text":"continue"}]}
			]
		}
	}`)
	payloadToolRound := []byte(`{
		"request": {
			"contents": [
				{"role":"user","parts":[{"text":"hello"}]},
				{"role":"model","parts":[{"text":"ok"}]},
				{"role":"user","parts":[{"text":"continue"}]},
				{"role":"model","parts":[{"functionCall":{"name":"view_file"}}]},
				{"role":"user","parts":[{"functionResponse":{"name":"view_file","response":{}}}]},
				{"role":"model","parts":[{"functionCall":{"name":"list_directory"}}]},
				{"role":"user","parts":[{"functionResponse":{"name":"list_directory","response":{}}}]}
			]
		}
	}`)
	payloadHeavyToolRound := []byte(`{
		"request": {
			"contents": [
				{"role":"user","parts":[{"text":"hello"}]},
				{"role":"model","parts":[{"text":"ok"}]},
				{"role":"user","parts":[{"text":"continue"}]},
				{"role":"model","parts":[{"functionCall":{"name":"view_file"}}]},
				{"role":"user","parts":[{"functionResponse":{"name":"view_file","response":{}}}]},
				{"role":"model","parts":[{"functionCall":{"name":"list_directory"}}]},
				{"role":"user","parts":[{"functionResponse":{"name":"list_directory","response":{}}}]},
				{"role":"model","parts":[{"functionCall":{"name":"view_file"}}]},
				{"role":"user","parts":[{"functionResponse":{"name":"view_file","response":{}}}]},
				{"role":"model","parts":[{"functionCall":{"name":"view_file"}}]},
				{"role":"user","parts":[{"functionResponse":{"name":"view_file","response":{}}}]}
			]
		}
	}`)

	buildRID := func(sessionID string, payload []byte) string {
		_, _, finalPayload, err := executor.buildRequest(
			context.Background(),
			auth,
			cliproxyexecutor.Request{},
			cliproxyexecutor.Options{Metadata: map[string]any{cliproxyexecutor.ExecutionSessionMetadataKey: sessionID}},
			"test-access-token",
			"gemini-2.5-pro",
			payload,
			false,
			"",
			"https://example.com",
		)
		if err != nil {
			t.Fatalf("buildRequest error: %v", err)
		}
		return gjson.GetBytes(finalPayload, "requestId").String()
	}

	first := buildRID("sess-a", payload)
	second := buildRID("sess-a", payloadSecond)
	third := buildRID("sess-a", payloadSecond)
	fourth := buildRID("sess-a", payloadToolRound)
	fifth := buildRID("sess-a", payloadHeavyToolRound)
	sixth := buildRID("sess-b", payload)

	firstParts := regexp.MustCompile(`^agent/[0-9]+/([0-9a-f-]+)/([0-9]+)$`).FindStringSubmatch(first)
	secondParts := regexp.MustCompile(`^agent/[0-9]+/([0-9a-f-]+)/([0-9]+)$`).FindStringSubmatch(second)
	thirdParts := regexp.MustCompile(`^agent/[0-9]+/([0-9a-f-]+)/([0-9]+)$`).FindStringSubmatch(third)
	fourthParts := regexp.MustCompile(`^agent/[0-9]+/([0-9a-f-]+)/([0-9]+)$`).FindStringSubmatch(fourth)
	fifthParts := regexp.MustCompile(`^agent/[0-9]+/([0-9a-f-]+)/([0-9]+)$`).FindStringSubmatch(fifth)
	sixthParts := regexp.MustCompile(`^agent/[0-9]+/([0-9a-f-]+)/([0-9]+)$`).FindStringSubmatch(sixth)
	if len(firstParts) != 3 || len(secondParts) != 3 || len(thirdParts) != 3 || len(fourthParts) != 3 || len(fifthParts) != 3 || len(sixthParts) != 3 {
		t.Fatalf("unexpected requestIds: first=%q second=%q third=%q fourth=%q fifth=%q sixth=%q", first, second, third, fourth, fifth, sixth)
	}
	if firstParts[1] != secondParts[1] {
		t.Fatalf("same execution session should reuse trajectory: %q vs %q", first, second)
	}
	if firstParts[1] != thirdParts[1] || thirdParts[1] != fourthParts[1] || fourthParts[1] != fifthParts[1] {
		t.Fatalf("same execution session should reuse trajectory across rounds: %q %q %q %q %q", first, second, third, fourth, fifth)
	}
	if firstParts[2] != "4" || secondParts[2] != "8" || thirdParts[2] != "11" || fourthParts[2] != "15" || fifthParts[2] != "21" {
		t.Fatalf("unexpected planner-response step progression: %q %q %q %q %q", first, second, third, fourth, fifth)
	}
	if sixthParts[1] == firstParts[1] {
		t.Fatalf("different execution session should get new trajectory: %q vs %q", first, sixth)
	}
	if sixthParts[2] != "4" {
		t.Fatalf("different execution session should restart at step 4: %q", sixth)
	}
}

func buildRequestBodyFromPayload(t *testing.T, modelName string) map[string]any {
	t.Helper()

	executor := &AntigravityExecutor{}
	auth := &cliproxyauth.Auth{}
	payload := []byte(`{
		"request": {
			"tools": [
				{
					"function_declarations": [
						{
							"name": "tool_1",
							"parametersJsonSchema": {
								"$schema": "http://json-schema.org/draft-07/schema#",
								"$id": "root-schema",
								"type": "object",
								"properties": {
									"$id": {"type": "string"},
									"arg": {
										"type": "object",
										"prefill": "hello",
										"properties": {
											"mode": {
												"type": "string",
												"deprecated": true,
												"enum": ["a", "b"],
												"enumTitles": ["A", "B"]
											}
										}
									}
								},
								"patternProperties": {
									"^x-": {"type": "string"}
								}
							}
						}
					]
				}
			]
		}
	}`)

	req, _, _, err := executor.buildRequest(context.Background(), auth, cliproxyexecutor.Request{}, cliproxyexecutor.Options{}, "token", modelName, payload, false, "", "https://example.com")
	if err != nil {
		t.Fatalf("buildRequest error: %v", err)
	}

	raw, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatalf("read request body error: %v", err)
	}

	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("unmarshal request body error: %v, body=%s", err, string(raw))
	}
	return body
}

func extractFirstFunctionDeclaration(t *testing.T, body map[string]any) map[string]any {
	t.Helper()

	request, ok := body["request"].(map[string]any)
	if !ok {
		t.Fatalf("request missing or invalid type")
	}
	tools, ok := request["tools"].([]any)
	if !ok || len(tools) == 0 {
		t.Fatalf("tools missing or empty")
	}
	tool, ok := tools[0].(map[string]any)
	if !ok {
		t.Fatalf("first tool invalid type")
	}
	decls, ok := tool["function_declarations"].([]any)
	if !ok || len(decls) == 0 {
		t.Fatalf("function_declarations missing or empty")
	}
	decl, ok := decls[0].(map[string]any)
	if !ok {
		t.Fatalf("first function declaration invalid type")
	}
	return decl
}

func assertSchemaSanitizedAndPropertyPreserved(t *testing.T, params map[string]any) {
	t.Helper()

	if _, ok := params["$id"]; ok {
		t.Fatalf("root $id should be removed from schema")
	}
	if _, ok := params["patternProperties"]; ok {
		t.Fatalf("patternProperties should be removed from schema")
	}

	props, ok := params["properties"].(map[string]any)
	if !ok {
		t.Fatalf("properties missing or invalid type")
	}
	if _, ok := props["$id"]; !ok {
		t.Fatalf("property named $id should be preserved")
	}

	arg, ok := props["arg"].(map[string]any)
	if !ok {
		t.Fatalf("arg property missing or invalid type")
	}
	if _, ok := arg["prefill"]; ok {
		t.Fatalf("prefill should be removed from nested schema")
	}

	argProps, ok := arg["properties"].(map[string]any)
	if !ok {
		t.Fatalf("arg.properties missing or invalid type")
	}
	mode, ok := argProps["mode"].(map[string]any)
	if !ok {
		t.Fatalf("mode property missing or invalid type")
	}
	if _, ok := mode["enumTitles"]; ok {
		t.Fatalf("enumTitles should be removed from nested schema")
	}
	if _, ok := mode["deprecated"]; ok {
		t.Fatalf("deprecated should be removed from nested schema")
	}
}
