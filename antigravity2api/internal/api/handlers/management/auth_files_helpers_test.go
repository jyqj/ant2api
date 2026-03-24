package management

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	coreauth "github.com/router-for-me/antigravity2api/sdk/cliproxy/auth"
)

func TestValidateJSONFileName(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantName  string
		wantOK    bool
		wantError string
	}{
		{name: "valid", input: "auth.json", wantName: "auth.json", wantOK: true},
		{name: "trims spaces", input: "  auth.json  ", wantName: "auth.json", wantOK: true},
		{name: "reject empty", input: "", wantError: "invalid name"},
		{name: "reject path", input: "foo/bar.json", wantError: "invalid name"},
		{name: "reject suffix", input: "auth.txt", wantError: "name must end with .json"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotName, gotOK, gotErr := validateJSONFileName(tt.input)
			if gotName != tt.wantName || gotOK != tt.wantOK || gotErr != tt.wantError {
				t.Fatalf("validateJSONFileName(%q) = (%q, %v, %q), want (%q, %v, %q)", tt.input, gotName, gotOK, gotErr, tt.wantName, tt.wantOK, tt.wantError)
			}
		})
	}
}

func TestAuthFileFullPath(t *testing.T) {
	authDir := t.TempDir()
	got := authFileFullPath(authDir, "foo.json")
	want := filepath.Join(authDir, "foo.json")
	if got != want {
		t.Fatalf("authFileFullPath() = %q, want %q", got, want)
	}

	got = authFileFullPath(authDir, "nested/foo.json")
	want = filepath.Join(authDir, "foo.json")
	if got != want {
		t.Fatalf("authFileFullPath() basename = %q, want %q", got, want)
	}
}

func TestFindAuthByNameOrID(t *testing.T) {
	manager := coreauth.NewManager(nil, nil, nil)
	auth := &coreauth.Auth{ID: "auth-1", FileName: "foo.json"}
	if _, err := manager.Register(nil, auth); err != nil {
		t.Fatalf("register auth: %v", err)
	}

	h := &Handler{authManager: manager}
	if got := h.findAuthByNameOrID("auth-1"); got == nil || got.ID != "auth-1" {
		t.Fatalf("findAuthByNameOrID by ID = %#v", got)
	}
	if got := h.findAuthByNameOrID("foo.json"); got == nil || got.ID != "auth-1" {
		t.Fatalf("findAuthByNameOrID by file = %#v", got)
	}
}

func TestJSONErrorHelpers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)

	jsonError(ctx, 400, "bad request")
	if rec.Code != 400 {
		t.Fatalf("jsonError code = %d", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal body: %v", err)
	}
	if body["error"] != "bad request" {
		t.Fatalf("jsonError body = %#v", body)
	}
}
