package synthesizer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/router-for-me/antigravity2api/internal/runtime/geminicli"
	coreauth "github.com/router-for-me/antigravity2api/sdk/cliproxy/auth"
)

// FileSynthesizer generates Auth entries from OAuth JSON files.
// It handles file-based authentication and Gemini virtual auth generation.
type FileSynthesizer struct{}

// NewFileSynthesizer creates a new FileSynthesizer instance.
func NewFileSynthesizer() *FileSynthesizer {
	return &FileSynthesizer{}
}

// Synthesize generates Auth entries from auth files in the auth directory.
func (s *FileSynthesizer) Synthesize(ctx *SynthesisContext) ([]*coreauth.Auth, error) {
	out := make([]*coreauth.Auth, 0, 16)
	if ctx == nil || ctx.AuthDir == "" {
		return out, nil
	}

	entries, err := os.ReadDir(ctx.AuthDir)
	if err != nil {
		// Not an error if directory doesn't exist
		return out, nil
	}

	now := ctx.Now
	cfg := ctx.Config

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasSuffix(strings.ToLower(name), ".json") {
			continue
		}
		full := filepath.Join(ctx.AuthDir, name)
		data, errRead := os.ReadFile(full)
		if errRead != nil || len(data) == 0 {
			continue
		}
		var metadata map[string]any
		if errUnmarshal := json.Unmarshal(data, &metadata); errUnmarshal != nil {
			continue
		}
		t, _ := metadata["type"].(string)
		if t == "" {
			continue
		}
		provider := normalizeOAuthFileProvider(t)
		label := provider
		if email, _ := metadata["email"].(string); email != "" {
			label = email
		}
		// Use relative path under authDir as ID to stay consistent with the file-based token store
		id := full
		if rel, errRel := filepath.Rel(ctx.AuthDir, full); errRel == nil && rel != "" {
			id = rel
		}
		// On Windows, normalize ID casing to avoid duplicate auth entries caused by case-insensitive paths.
		if runtime.GOOS == "windows" {
			id = strings.ToLower(id)
		}

		proxyURL := ""
		if p, ok := metadata["proxy_url"].(string); ok {
			proxyURL = p
		}

		prefix := ""
		if rawPrefix, ok := metadata["prefix"].(string); ok {
			trimmed := strings.TrimSpace(rawPrefix)
			trimmed = strings.Trim(trimmed, "/")
			if trimmed != "" && !strings.Contains(trimmed, "/") {
				prefix = trimmed
			}
		}

		disabled, _ := metadata["disabled"].(bool)
		status := coreauth.StatusActive
		if disabled {
			status = coreauth.StatusDisabled
		}

		// Read per-account excluded models from the OAuth JSON file
		perAccountExcluded := extractExcludedModelsFromMetadata(metadata)

		a := &coreauth.Auth{
			ID:       id,
			Provider: provider,
			Label:    label,
			Prefix:   prefix,
			Status:   status,
			Disabled: disabled,
			Attributes: map[string]string{
				"source": full,
				"path":   full,
			},
			ProxyURL:  proxyURL,
			Metadata:  metadata,
			CreatedAt: now,
			UpdatedAt: now,
		}
		// Read priority from auth file
		if rawPriority, ok := metadata["priority"]; ok {
			switch v := rawPriority.(type) {
			case float64:
				a.Attributes["priority"] = strconv.Itoa(int(v))
			case string:
				priority := strings.TrimSpace(v)
				if _, errAtoi := strconv.Atoi(priority); errAtoi == nil {
					a.Attributes["priority"] = priority
				}
			}
		}
		ApplyAuthExcludedModelsMeta(a, cfg, perAccountExcluded, "oauth")
		out = append(out, a)
		out = append(out, SynthesizeGeminiVirtualAuths(a, metadata, now)...)
	}
	return out, nil
}

func normalizeOAuthFileProvider(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "gemini":
		return "gemini-cli"
	default:
		return strings.ToLower(strings.TrimSpace(raw))
	}
}

func SynthesizeGeminiVirtualAuths(primary *coreauth.Auth, metadata map[string]any, now time.Time) []*coreauth.Auth {
	if primary == nil || metadata == nil {
		return nil
	}
	if primary.Provider != "gemini-cli" {
		return nil
	}
	projectIDs := splitGeminiProjectIDs(metadata)
	if len(projectIDs) == 0 {
		return nil
	}
	email, _ := metadata["email"].(string)
	shared := geminicli.NewSharedCredential(primary.ID, email, metadata, projectIDs)
	primary.Runtime = shared
	if len(projectIDs) == 1 {
		return nil
	}

	virtuals := make([]*coreauth.Auth, 0, len(projectIDs)-1)
	for _, projectID := range projectIDs[1:] {
		virtual := *primary
		virtual.ID = buildGeminiVirtualID(primary.ID, projectID)
		virtual.CreatedAt = now
		virtual.UpdatedAt = now
		virtual.Attributes = cloneStringMap(primary.Attributes)
		virtual.Metadata = cloneAnyMap(primary.Metadata)
		if virtual.Metadata == nil {
			virtual.Metadata = make(map[string]any, 1)
		}
		virtual.Metadata["project_id"] = projectID
		virtual.Runtime = geminicli.NewVirtualCredential(projectID, shared)
		virtuals = append(virtuals, &virtual)
	}
	return virtuals
}

func splitGeminiProjectIDs(metadata map[string]any) []string {
	if metadata == nil {
		return nil
	}
	raw, _ := metadata["project_id"].(string)
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}

	seen := make(map[string]struct{})
	out := make([]string, 0, 4)
	for _, part := range strings.Split(raw, ",") {
		projectID := strings.TrimSpace(part)
		if projectID == "" {
			continue
		}
		if _, exists := seen[projectID]; exists {
			continue
		}
		seen[projectID] = struct{}{}
		out = append(out, projectID)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func buildGeminiVirtualID(baseID, projectID string) string {
	projectID = strings.TrimSpace(projectID)
	if projectID == "" {
		projectID = "project"
	}
	replacer := strings.NewReplacer("/", "_", "\\", "_", " ", "_")
	projectID = replacer.Replace(projectID)
	projectID = strings.Trim(projectID, "_")
	if projectID == "" {
		projectID = "project"
	}
	return baseID + "::" + projectID
}

func cloneStringMap(input map[string]string) map[string]string {
	if len(input) == 0 {
		return nil
	}
	out := make(map[string]string, len(input))
	for key, value := range input {
		out[key] = value
	}
	return out
}

func cloneAnyMap(input map[string]any) map[string]any {
	if len(input) == 0 {
		return nil
	}
	out := make(map[string]any, len(input))
	for key, value := range input {
		out[key] = value
	}
	return out
}

// extractExcludedModelsFromMetadata reads per-account excluded models from the OAuth JSON metadata.
// Supports both "excluded_models" and "excluded-models" keys, and accepts both []string and []interface{}.
func extractExcludedModelsFromMetadata(metadata map[string]any) []string {
	if metadata == nil {
		return nil
	}
	// Try both key formats
	raw, ok := metadata["excluded_models"]
	if !ok {
		raw, ok = metadata["excluded-models"]
	}
	if !ok || raw == nil {
		return nil
	}
	var stringSlice []string
	switch v := raw.(type) {
	case []string:
		stringSlice = v
	case []interface{}:
		stringSlice = make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				stringSlice = append(stringSlice, s)
			}
		}
	default:
		return nil
	}
	result := make([]string, 0, len(stringSlice))
	for _, s := range stringSlice {
		if trimmed := strings.TrimSpace(s); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
