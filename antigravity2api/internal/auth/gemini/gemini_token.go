package gemini

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/router-for-me/antigravity2api/internal/misc"
	log "github.com/sirupsen/logrus"
)

type GeminiTokenStorage struct {
	Token     any            `json:"token"`
	ProjectID string         `json:"project_id,omitempty"`
	Email     string         `json:"email"`
	Auto      bool           `json:"auto,omitempty"`
	Checked   bool           `json:"checked,omitempty"`
	Type      string         `json:"type"`
	Metadata  map[string]any `json:"-"`
}

func (ts *GeminiTokenStorage) SetMetadata(meta map[string]any) {
	ts.Metadata = meta
}

func (ts *GeminiTokenStorage) SaveTokenToFile(authFilePath string) error {
	misc.LogSavingCredentials(authFilePath)
	ts.Type = "gemini-cli"
	data, err := misc.MergeMetadata(ts, ts.Metadata)
	if err != nil {
		return fmt.Errorf("failed to merge metadata: %w", err)
	}
	if err = os.MkdirAll(filepath.Dir(authFilePath), 0o700); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	f, err := os.Create(authFilePath)
	if err != nil {
		return fmt.Errorf("failed to create token file: %w", err)
	}
	defer func() {
		if errClose := f.Close(); errClose != nil {
			log.Errorf("failed to close file: %v", errClose)
		}
	}()
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err = enc.Encode(data); err != nil {
		return fmt.Errorf("failed to write token to file: %w", err)
	}
	return nil
}

func CredentialFileName(email, projectID string) string {
	email = strings.TrimSpace(email)
	projectID = strings.TrimSpace(projectID)
	if email == "" {
		email = "gemini"
	}
	if projectID == "" {
		return fmt.Sprintf("gemini-%s.json", email)
	}
	if strings.EqualFold(projectID, "all") || strings.Contains(projectID, ",") {
		return fmt.Sprintf("gemini-%s-all.json", email)
	}
	return fmt.Sprintf("gemini-%s-%s.json", email, projectID)
}
