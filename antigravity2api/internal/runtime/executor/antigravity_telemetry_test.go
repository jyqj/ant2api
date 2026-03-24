package executor

import (
	"testing"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

func TestEstimateCascadeCredits_TextOnly(t *testing.T) {
	payload := `{"request":{"contents":[{"parts":[{"text":"Hello world"}]}]}}`
	prompt, flow := estimateCascadeCredits([]byte(payload), 0)
	if prompt < 1 {
		t.Fatalf("expected prompt credits >= 1, got %d", prompt)
	}
	if flow != 1 {
		t.Fatalf("expected flow credits = 1 for non-tool request, got %d", flow)
	}
}

func TestEstimateCascadeCredits_WithTools(t *testing.T) {
	payload := `{"request":{"contents":[{"parts":[{"text":"run ls"},{"functionCall":{"name":"bash","args":{"command":"ls"}}}]}]}}`
	_, flow := estimateCascadeCredits([]byte(payload), 3)
	if flow != 4 {
		t.Fatalf("expected flow credits = 1 + stepIndex(3) = 4, got %d", flow)
	}
}

func TestEstimateCascadeCredits_MultimodalPDF(t *testing.T) {
	payload := `{"request":{"contents":[{"parts":[{"text":"read this"},{"inlineData":{"mimeType":"application/pdf","data":"base64..."}}]}]}}`
	prompt, _ := estimateCascadeCredits([]byte(payload), 0)
	if prompt < 1 {
		t.Fatalf("expected prompt credits >= 1 with PDF, got %d", prompt)
	}
}

func TestEstimateCascadeCredits_FileData(t *testing.T) {
	payload := `{"request":{"contents":[{"parts":[{"fileData":{"mimeType":"image/png","fileUri":"https://example.com/img.png"}}]}]}}`
	prompt, _ := estimateCascadeCredits([]byte(payload), 0)
	if prompt < 1 {
		t.Fatalf("expected prompt credits >= 1 with fileData, got %d", prompt)
	}
}

func TestEstimateCascadeCredits_LargeInput(t *testing.T) {
	longText := make([]byte, 200000)
	for i := range longText {
		longText[i] = 'a'
	}
	payload := `{"request":{"contents":[{"parts":[{"text":""}]}]}}`
	payload, _ = sjson.Set(payload, "request.contents.0.parts.0.text", string(longText))
	prompt, _ := estimateCascadeCredits([]byte(payload), 0)
	if prompt > 50 {
		t.Fatalf("expected prompt credits capped at 50, got %d", prompt)
	}
	if prompt < 40 {
		t.Fatalf("expected prompt credits ~50 for 200k chars, got %d", prompt)
	}
}

func TestEstimateCascadeCredits_SystemInstruction(t *testing.T) {
	longSys := make([]byte, 8000)
	for i := range longSys {
		longSys[i] = 'x'
	}
	payload := `{"request":{"systemInstruction":{"parts":[{"text":""}]},"contents":[{"parts":[{"text":"hi"}]}]}}`
	payload, _ = sjson.Set(payload, "request.systemInstruction.parts.0.text", string(longSys))
	prompt, _ := estimateCascadeCredits([]byte(payload), 0)
	if prompt < 2 {
		t.Fatalf("expected prompt credits >= 2 with 8k system prompt, got %d", prompt)
	}
}

func TestStripDeniedUrls_EmptyPayload(t *testing.T) {
	result := stripDeniedUrlsFromPayload(nil, nil, "", nil, "", nil)
	if result != nil {
		t.Fatalf("expected nil for nil payload")
	}
}

func TestStripDeniedUrls_NoUrls(t *testing.T) {
	payload := []byte(`{"request":{"contents":[{"parts":[{"text":"hello"}]}]}}`)
	result := stripDeniedUrlsFromPayload(nil, nil, "", nil, "proj", payload)
	if string(result) != string(payload) {
		t.Fatalf("expected unchanged payload when no URLs present")
	}
}

func TestChatRequestRecordFieldExtraction(t *testing.T) {
	payload := []byte(`{
		"requestId": "agent/1773285222788/123e4567-e89b-12d3-a456-426614174000/4",
		"requestType": "agent",
		"model": "gemini-2.5-pro"
	}`)

	reqID := gjson.GetBytes(payload, "requestId").String()
	reqType := gjson.GetBytes(payload, "requestType").String()
	model := gjson.GetBytes(payload, "model").String()

	if reqID != "agent/1773285222788/123e4567-e89b-12d3-a456-426614174000/4" {
		t.Fatalf("expected live-style requestId, got '%s'", reqID)
	}
	if reqType != "agent" {
		t.Fatalf("expected requestType 'agent', got '%s'", reqType)
	}
	if model != "gemini-2.5-pro" {
		t.Fatalf("expected model 'gemini-2.5-pro', got '%s'", model)
	}
}

func TestChatRequestRecordUserStatusUnwrap(t *testing.T) {
	wrapper := map[string]any{
		"userStatus": map[string]any{
			"isEnabled":       true,
			"hasUsedAntigravity": true,
			"email":           "test@example.com",
		},
		"planInfo": map[string]any{
			"planName": "Antigravity",
		},
	}

	var userStatus map[string]any
	if inner, ok := wrapper["userStatus"].(map[string]any); ok {
		userStatus = inner
	} else {
		userStatus = wrapper
	}

	if enabled, ok := userStatus["isEnabled"].(bool); !ok || !enabled {
		t.Fatalf("expected unwrapped userStatus.isEnabled = true")
	}
	if _, hasPlan := userStatus["planInfo"]; hasPlan {
		t.Fatalf("unwrapped userStatus should not contain planInfo")
	}
}
