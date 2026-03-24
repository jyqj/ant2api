package auth

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/router-for-me/antigravity2api/internal/auth/antigravity"
	cliproxyauth "github.com/router-for-me/antigravity2api/sdk/cliproxy/auth"
)

func TestExtractAccessToken(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		metadata map[string]any
		expected string
	}{
		{
			"antigravity top-level access_token",
			map[string]any{"access_token": "tok-abc"},
			"tok-abc",
		},
		{
			"gemini nested token.access_token",
			map[string]any{
				"token": map[string]any{"access_token": "tok-nested"},
			},
			"tok-nested",
		},
		{
			"top-level takes precedence over nested",
			map[string]any{
				"access_token": "tok-top",
				"token":        map[string]any{"access_token": "tok-nested"},
			},
			"tok-top",
		},
		{
			"empty metadata",
			map[string]any{},
			"",
		},
		{
			"whitespace-only access_token",
			map[string]any{"access_token": "   "},
			"",
		},
		{
			"wrong type access_token",
			map[string]any{"access_token": 12345},
			"",
		},
		{
			"token is not a map",
			map[string]any{"token": "not-a-map"},
			"",
		},
		{
			"nested whitespace-only",
			map[string]any{
				"token": map[string]any{"access_token": "  "},
			},
			"",
		},
		{
			"fallback to nested when top-level empty",
			map[string]any{
				"access_token": "",
				"token":        map[string]any{"access_token": "tok-fallback"},
			},
			"tok-fallback",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := extractAccessToken(tt.metadata)
			if got != tt.expected {
				t.Errorf("extractAccessToken() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestReadAuthFile_BackfillsAntigravityRuntimeProfile(t *testing.T) {
	t.Setenv("ANTIGRAVITY_IDE_VERSION", "9.9.9")
	t.Setenv("ANTIGRAVITY_PLATFORM", "linux/amd64")
	t.Setenv("ANTIGRAVITY_METADATA_VERSION", "1.107.0")

	dir := t.TempDir()
	path := filepath.Join(dir, "antigravity.json")
	raw := map[string]any{
		"type":       "antigravity",
		"email":      "user@example.com",
		"project_id": "runtime-project-123",
	}
	bytes, err := json.Marshal(raw)
	if err != nil {
		t.Fatalf("marshal seed file: %v", err)
	}
	if err := os.WriteFile(path, bytes, 0o600); err != nil {
		t.Fatalf("write seed file: %v", err)
	}

	store := NewFileTokenStore()
	auth, err := store.readAuthFile(path, dir)
	if err != nil {
		t.Fatalf("readAuthFile error: %v", err)
	}
	if auth == nil {
		t.Fatal("expected auth")
	}
	if got := auth.Metadata["metadata_version"]; got != "1.107.0" {
		t.Fatalf("metadata_version = %#v", got)
	}
	if got := auth.Metadata["ide_version"]; got != "9.9.9" {
		t.Fatalf("ide_version = %#v", got)
	}
	if got := auth.Metadata["platform"]; got != "LINUX_AMD64" {
		t.Fatalf("platform = %#v", got)
	}
	if got := auth.Metadata["device_fingerprint"]; got == nil || got == "" {
		t.Fatalf("device_fingerprint = %#v", got)
	}
	if got := auth.Metadata["antigravity_session_id"]; got == nil || got == "" {
		t.Fatalf("antigravity_session_id = %#v", got)
	}

	persisted, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read persisted file: %v", err)
	}
	var rewritten map[string]any
	if err := json.Unmarshal(persisted, &rewritten); err != nil {
		t.Fatalf("unmarshal persisted file: %v", err)
	}
	if rewritten["metadata_version"] != "1.107.0" {
		t.Fatalf("persisted metadata_version = %#v", rewritten["metadata_version"])
	}
	if rewritten["ide_version"] != "9.9.9" {
		t.Fatalf("persisted ide_version = %#v", rewritten["ide_version"])
	}
	if rewritten["platform"] != "LINUX_AMD64" {
		t.Fatalf("persisted platform = %#v", rewritten["platform"])
	}
	if rewritten["antigravity_session_id"] == nil || rewritten["antigravity_session_id"] == "" {
		t.Fatalf("persisted antigravity_session_id = %#v", rewritten["antigravity_session_id"])
	}
}

func TestReadAuthFile_RejectsUnbootstrappedAntigravityAuth(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "antigravity.json")
	raw := map[string]any{
		"type":  "antigravity",
		"email": "user@example.com",
	}
	bytes, err := json.Marshal(raw)
	if err != nil {
		t.Fatalf("marshal seed file: %v", err)
	}
	if err := os.WriteFile(path, bytes, 0o600); err != nil {
		t.Fatalf("write seed file: %v", err)
	}

	store := NewFileTokenStore()
	auth, err := store.readAuthFile(path, dir)
	if err != nil {
		t.Fatalf("expected pending auth, got error %v", err)
	}
	if auth == nil {
		t.Fatal("expected auth")
	}
	if !auth.Disabled || auth.Status != cliproxyauth.StatusPending {
		t.Fatalf("expected pending-disabled auth, got %#v", auth)
	}
	if got := auth.Metadata[antigravity.BootstrapPendingMetadataKey]; got != true {
		t.Fatalf("bootstrap_pending = %#v", got)
	}
}
