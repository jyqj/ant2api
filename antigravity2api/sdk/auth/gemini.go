package auth

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/router-for-me/antigravity2api/internal/auth/gemini"
	"github.com/router-for-me/antigravity2api/internal/config"
	coreauth "github.com/router-for-me/antigravity2api/sdk/cliproxy/auth"
)

type GeminiAuthenticator struct{}

func NewGeminiAuthenticator() Authenticator {
	return &GeminiAuthenticator{}
}

func (a *GeminiAuthenticator) Provider() string {
	return "gemini-cli"
}

func (a *GeminiAuthenticator) RefreshLead() *time.Duration {
	d := 5 * time.Minute
	return &d
}

func (a *GeminiAuthenticator) Login(ctx context.Context, cfg *config.Config, opts *LoginOptions) (*coreauth.Auth, error) {
	if cfg == nil {
		return nil, fmt.Errorf("cliproxy auth: configuration is required")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if opts == nil {
		opts = &LoginOptions{}
	}

	storage := gemini.GeminiTokenStorage{
		ProjectID: strings.TrimSpace(opts.ProjectID),
	}
	authSvc := gemini.NewGeminiAuth()
	_, err := authSvc.GetAuthenticatedClient(ctx, &storage, cfg, &gemini.WebLoginOptions{
		NoBrowser:    opts.NoBrowser,
		CallbackPort: opts.CallbackPort,
		Prompt:       opts.Prompt,
	})
	if err != nil {
		return nil, fmt.Errorf("gemini cli authentication failed: %w", err)
	}
	if errSetup := gemini.EnsureProjectAndOnboard(ctx, cfg, "", &storage, opts.ProjectID); errSetup != nil {
		fmt.Printf("Gemini CLI project setup pending: %v\n", errSetup)
	}

	fileName := gemini.CredentialFileName(storage.Email, storage.ProjectID)
	metadata := map[string]any{
		"type":       "gemini-cli",
		"email":      strings.TrimSpace(storage.Email),
		"project_id": strings.TrimSpace(storage.ProjectID),
	}
	if storage.Token != nil {
		metadata["token"] = storage.Token
	}
	if tokenMap, ok := storage.Token.(map[string]any); ok {
		for _, key := range []string{"access_token", "refresh_token", "token_type", "expiry", "expires_in"} {
			if value, exists := tokenMap[key]; exists && value != nil {
				metadata[key] = value
			}
		}
	}

	label := strings.TrimSpace(storage.Email)
	if label == "" {
		label = "gemini-cli"
	}
	return &coreauth.Auth{
		ID:       fileName,
		Provider: a.Provider(),
		FileName: fileName,
		Label:    label,
		Storage:  &storage,
		Status:   coreauth.StatusActive,
		Metadata: metadata,
	}, nil
}
