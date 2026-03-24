package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/router-for-me/antigravity2api/internal/auth/antigravity"
	cliproxyauth "github.com/router-for-me/antigravity2api/sdk/cliproxy/auth"
)

func TestGitTokenStoreReadAuthFile_PendingUnbootstrappedAntigravityAuth(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad-antigravity.json")
	raw, err := json.Marshal(map[string]any{
		"type":  "antigravity",
		"email": "user@example.com",
	})
	if err != nil {
		t.Fatalf("marshal auth: %v", err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatalf("write auth: %v", err)
	}

	store := &GitTokenStore{}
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

func TestObjectTokenStoreReadAuthFile_PendingUnbootstrappedAntigravityAuth(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad-antigravity.json")
	raw, err := json.Marshal(map[string]any{
		"type":  "antigravity",
		"email": "user@example.com",
	})
	if err != nil {
		t.Fatalf("marshal auth: %v", err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatalf("write auth: %v", err)
	}

	store := &ObjectTokenStore{}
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
