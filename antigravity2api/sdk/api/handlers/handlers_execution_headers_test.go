package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/router-for-me/antigravity2api/internal/registry"
	coreauth "github.com/router-for-me/antigravity2api/sdk/cliproxy/auth"
	coreexecutor "github.com/router-for-me/antigravity2api/sdk/cliproxy/executor"
	sdkconfig "github.com/router-for-me/antigravity2api/sdk/config"
)

type executionHeadersCaptureExecutor struct {
	headers  http.Header
	metadata map[string]any
}

func (e *executionHeadersCaptureExecutor) Identifier() string { return "claude" }

func (e *executionHeadersCaptureExecutor) Execute(ctx context.Context, auth *coreauth.Auth, req coreexecutor.Request, opts coreexecutor.Options) (coreexecutor.Response, error) {
	e.headers = opts.Headers.Clone()
	if len(opts.Metadata) > 0 {
		e.metadata = make(map[string]any, len(opts.Metadata))
		for k, v := range opts.Metadata {
			e.metadata[k] = v
		}
	}
	return coreexecutor.Response{Payload: []byte(`{"ok":true}`)}, nil
}

func (e *executionHeadersCaptureExecutor) ExecuteStream(context.Context, *coreauth.Auth, coreexecutor.Request, coreexecutor.Options) (*coreexecutor.StreamResult, error) {
	return nil, errors.New("not implemented")
}

func (e *executionHeadersCaptureExecutor) Refresh(ctx context.Context, auth *coreauth.Auth) (*coreauth.Auth, error) {
	return auth, nil
}

func (e *executionHeadersCaptureExecutor) CountTokens(context.Context, *coreauth.Auth, coreexecutor.Request, coreexecutor.Options) (coreexecutor.Response, error) {
	return coreexecutor.Response{}, errors.New("not implemented")
}

func (e *executionHeadersCaptureExecutor) HttpRequest(context.Context, *coreauth.Auth, *http.Request) (*http.Response, error) {
	return nil, errors.New("not implemented")
}

type executionHeadersHandlerStub struct{}

func (executionHeadersHandlerStub) HandlerType() string      { return "claude" }
func (executionHeadersHandlerStub) Models() []map[string]any { return nil }

func TestExecuteWithAuthManager_ForwardsAnthropicSemanticsHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)

	executor := &executionHeadersCaptureExecutor{}
	manager := coreauth.NewManager(nil, nil, nil)
	manager.RegisterExecutor(executor)

	auth := &coreauth.Auth{ID: "auth-anthropic", Provider: executor.Identifier(), Status: coreauth.StatusActive}
	if _, err := manager.Register(context.Background(), auth); err != nil {
		t.Fatalf("Register auth: %v", err)
	}
	registry.GetGlobalRegistry().RegisterClient(auth.ID, auth.Provider, []*registry.ModelInfo{{ID: "claude-sonnet-4-5"}})
	t.Cleanup(func() {
		registry.GetGlobalRegistry().UnregisterClient(auth.ID)
	})

	base := NewBaseAPIHandlers(&sdkconfig.SDKConfig{}, manager)
	w := httptest.NewRecorder()
	ginCtx, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	req.Header.Add("Anthropic-Beta", "code-execution-2025-08-25")
	req.Header.Add("anthropic-beta", "code-execution-web-tools-2026-02-09, code-execution-2025-08-25")
	req.Header.Set("Anthropic-Version", "2023-06-01")
	ginCtx.Request = req

	ctx, cancel := base.GetContextWithCancel(executionHeadersHandlerStub{}, ginCtx, context.Background())
	defer cancel(nil)

	payload, _, errMsg := base.ExecuteWithAuthManager(ctx, "claude", "claude-sonnet-4-5", []byte(`{"model":"claude-sonnet-4-5"}`), "")
	if errMsg != nil {
		t.Fatalf("ExecuteWithAuthManager error: %v", errMsg.Error)
	}
	if string(payload) != `{"ok":true}` {
		t.Fatalf("payload = %s", string(payload))
	}
	if got := executor.headers.Get("Anthropic-Beta"); got != "code-execution-2025-08-25,code-execution-web-tools-2026-02-09" {
		t.Fatalf("Anthropic-Beta = %q", got)
	}
	if got := executor.headers.Get("Anthropic-Version"); got != "2023-06-01" {
		t.Fatalf("Anthropic-Version = %q", got)
	}
	if got := executor.metadata[coreexecutor.AnthropicBetaMetadataKey]; got != "code-execution-2025-08-25,code-execution-web-tools-2026-02-09" {
		t.Fatalf("metadata anthropic beta = %#v", got)
	}
	if got := executor.metadata[coreexecutor.AnthropicVersionMetadataKey]; got != "2023-06-01" {
		t.Fatalf("metadata anthropic version = %#v", got)
	}
}

func TestExecuteWithAuthManager_DoesNotForwardXGoogApiClient(t *testing.T) {
	gin.SetMode(gin.TestMode)

	executor := &executionHeadersCaptureExecutor{}
	manager := coreauth.NewManager(nil, nil, nil)
	manager.RegisterExecutor(executor)

	auth := &coreauth.Auth{ID: "auth-anthropic-no-xgoog", Provider: executor.Identifier(), Status: coreauth.StatusActive}
	if _, err := manager.Register(context.Background(), auth); err != nil {
		t.Fatalf("Register auth: %v", err)
	}
	registry.GetGlobalRegistry().RegisterClient(auth.ID, auth.Provider, []*registry.ModelInfo{{ID: "claude-sonnet-4-5"}})
	t.Cleanup(func() {
		registry.GetGlobalRegistry().UnregisterClient(auth.ID)
	})

	base := NewBaseAPIHandlers(&sdkconfig.SDKConfig{}, manager)
	w := httptest.NewRecorder()
	ginCtx, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	req.Header.Set("X-Goog-Api-Client", "gl-go/1.27.0 gccl/0.225.0")
	ginCtx.Request = req

	ctx, cancel := base.GetContextWithCancel(executionHeadersHandlerStub{}, ginCtx, context.Background())
	defer cancel(nil)

	_, _, errMsg := base.ExecuteWithAuthManager(ctx, "claude", "claude-sonnet-4-5", []byte(`{"model":"claude-sonnet-4-5"}`), "")
	if errMsg != nil {
		t.Fatalf("ExecuteWithAuthManager error: %v", errMsg.Error)
	}
	if executor.headers != nil {
		if got := executor.headers.Get("X-Goog-Api-Client"); got != "" {
			t.Fatalf("unexpected X-Goog-Api-Client passthrough: %q", got)
		}
	}
}
