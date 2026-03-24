package auth

import (
	"context"
	"testing"

	cliproxyexecutor "github.com/router-for-me/antigravity2api/sdk/cliproxy/executor"
)

func TestEnsureRequestedModelMetadata_PreservesExistingMap(t *testing.T) {
	opts := cliproxyexecutor.Options{
		Metadata: map[string]any{
			"foo": "bar",
		},
	}

	got := ensureRequestedModelMetadata(opts, "model-a")
	if got.Metadata[cliproxyexecutor.RequestedModelMetadataKey] != "model-a" {
		t.Fatalf("requested model metadata missing: %#v", got.Metadata)
	}
	if got.Metadata["foo"] != "bar" {
		t.Fatalf("existing metadata lost: %#v", got.Metadata)
	}
}

func TestPublishSelectedAuthMetadata_InvokesCallback(t *testing.T) {
	var callbackValue string
	meta := map[string]any{
		cliproxyexecutor.SelectedAuthCallbackMetadataKey: func(v string) { callbackValue = v },
	}

	publishSelectedAuthMetadata(meta, "auth-123")
	if meta[cliproxyexecutor.SelectedAuthMetadataKey] != "auth-123" {
		t.Fatalf("selected auth metadata missing: %#v", meta)
	}
	if callbackValue != "auth-123" {
		t.Fatalf("callbackValue = %q", callbackValue)
	}
}

func TestPrepareMixedExecution_RewritesModelAndPublishesMetadata(t *testing.T) {
	m := NewManager(nil, nil, nil)
	auth := &Auth{
		ID:       "auth-1",
		Provider: "antigravity",
		Prefix:   "teamA",
	}
	req := cliproxyexecutor.Request{Model: "teamA/gpt-5"}
	opts := cliproxyexecutor.Options{
		Metadata: map[string]any{"seed": "x"},
	}

	_, execReq := m.prepareMixedExecution(context.Background(), auth, "antigravity", req, req.Model, opts)
	if execReq.Model != "gpt-5" {
		t.Fatalf("execReq.Model = %q, want %q", execReq.Model, "gpt-5")
	}
	if opts.Metadata[cliproxyexecutor.SelectedAuthMetadataKey] != "auth-1" {
		t.Fatalf("selected auth metadata missing: %#v", opts.Metadata)
	}
}
