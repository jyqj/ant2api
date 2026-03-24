package store

import (
	"context"
	"fmt"
	"strings"

	"github.com/router-for-me/antigravity2api/internal/auth/antigravity"
	"github.com/router-for-me/antigravity2api/internal/config"
)

func metadataStringValue(raw any) string {
	value, _ := raw.(string)
	return strings.TrimSpace(value)
}

func extractAntigravityAccessToken(metadata map[string]any) string {
	if metadata == nil {
		return ""
	}
	if token := metadataStringValue(metadata["access_token"]); token != "" {
		return token
	}
	if nested, ok := metadata["token"].(map[string]any); ok {
		if token := metadataStringValue(nested["access_token"]); token != "" {
			return token
		}
	}
	return ""
}

func bootstrapAntigravityMetadata(metadata map[string]any) (*antigravity.AccountBootstrapState, error) {
	if metadata == nil {
		return nil, fmt.Errorf("invalid antigravity auth metadata")
	}
	proxyURL := metadataStringValue(metadata["proxy_url"])
	authSvc := antigravity.NewAntigravityAuthWithProxyURL(&config.Config{}, proxyURL)
	bootstrap, err := authSvc.BootstrapAccountState(context.Background(), extractAntigravityAccessToken(metadata), metadata)
	if bootstrap == nil {
		bootstrap = &antigravity.AccountBootstrapState{}
	}
	antigravity.ApplyBootstrapMetadata(metadata, bootstrap, err)
	return bootstrap, err
}
