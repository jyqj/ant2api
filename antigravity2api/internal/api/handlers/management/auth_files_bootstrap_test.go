package management

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/router-for-me/antigravity2api/internal/auth/antigravity"
	"github.com/router-for-me/antigravity2api/internal/config"
	coreauth "github.com/router-for-me/antigravity2api/sdk/cliproxy/auth"
)

func TestRegisterAuthFromFile_PersistsPendingAntigravityBootstrap(t *testing.T) {
	manager := coreauth.NewManager(nil, nil, nil)
	authDir := t.TempDir()
	h := NewHandlerWithoutConfigFilePath(&config.Config{AuthDir: authDir}, manager)

	path := filepath.Join(authDir, "bad-antigravity.json")
	data, err := json.Marshal(map[string]any{
		"type":  "antigravity",
		"email": "user@example.com",
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	if err = h.registerAuthFromFile(context.Background(), path, data); err != nil {
		t.Fatalf("registerAuthFromFile error: %v", err)
	}
	authEntry := h.findAuthByNameOrID("bad-antigravity.json")
	if authEntry == nil {
		t.Fatal("expected auth to be registered")
	}
	if !authEntry.Disabled || authEntry.Status != coreauth.StatusPending {
		t.Fatalf("expected pending-disabled auth, got %#v", authEntry)
	}
	if got := authEntry.Metadata[antigravity.BootstrapPendingMetadataKey]; got != true {
		t.Fatalf("bootstrap_pending = %#v", got)
	}
}
