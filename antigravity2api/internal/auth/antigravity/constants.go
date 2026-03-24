// Package antigravity provides OAuth2 authentication functionality for the Antigravity provider.
package antigravity

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strings"
)

// OAuth client credentials and configuration
const (
	ClientID     = "REDACTED_GOOGLE_CLIENT_ID_ANTIGRAVITY"
	ClientSecret = "REDACTED_GOOGLE_CLIENT_SECRET_ANTIGRAVITY"
	CallbackPort = 51121
)

// Scopes defines the OAuth scopes required for Antigravity authentication
var Scopes = []string{
	"https://www.googleapis.com/auth/cloud-platform",
	"https://www.googleapis.com/auth/userinfo.email",
	"https://www.googleapis.com/auth/userinfo.profile",
	"https://www.googleapis.com/auth/cclog",
	"https://www.googleapis.com/auth/experimentsandconfigs",
}

// OAuth2 endpoints for Google authentication
const (
	TokenEndpoint    = "https://oauth2.googleapis.com/token"
	AuthEndpoint     = "https://accounts.google.com/o/oauth2/v2/auth"
	UserInfoEndpoint = "https://www.googleapis.com/oauth2/v2/userinfo"
)

// Antigravity API configuration
const (
	APIEndpoint                      = "https://daily-cloudcode-pa.googleapis.com"
	APIVersion                       = "v1internal"
	APIClient                        = "gl-node/22.21.1"
	StartupIdeType                   = "ANTIGRAVITY"
	StartupIDEName                   = "antigravity"
	AntigravityIDEVersionEnvVar      = "ANTIGRAVITY_IDE_VERSION"
	AntigravityMetadataVersionEnvVar = "ANTIGRAVITY_METADATA_VERSION"
	AntigravityPlatformEnvVar        = "ANTIGRAVITY_PLATFORM"
	defaultStartupIDEVersion         = "1.20.5"
	defaultCoreMetadataVersion       = "1.20.5"
	defaultStartupPlatform           = "DARWIN_ARM64"
)

type startupClientMetadata struct {
	IdeType       string `json:"ideType"`
	IdeVersion    string `json:"ideVersion"`
	PluginVersion string `json:"pluginVersion"`
	Platform      string `json:"platform"`
}

func metadataStringValue(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(typed)
	case []byte:
		return strings.TrimSpace(string(typed))
	default:
		return strings.TrimSpace(fmt.Sprint(typed))
	}
}

func CurrentStartupIDEVersion() string {
	if version := strings.TrimSpace(os.Getenv(AntigravityIDEVersionEnvVar)); version != "" {
		return version
	}
	return defaultStartupIDEVersion
}

func CurrentStartupPlatform() string {
	if platform := normalizeStartupPlatform(os.Getenv(AntigravityPlatformEnvVar)); platform != "" {
		return platform
	}
	return detectStartupPlatform()
}

func CurrentCoreMetadataVersion() string {
	if version := strings.TrimSpace(os.Getenv(AntigravityMetadataVersionEnvVar)); version != "" {
		return version
	}
	return defaultCoreMetadataVersion
}

func CurrentClientMetadata() string {
	meta := startupClientMetadata{
		IdeType:       StartupIdeType,
		IdeVersion:    CurrentStartupIDEVersion(),
		PluginVersion: CurrentStartupIDEVersion(),
		Platform:      CurrentStartupPlatform(),
	}
	raw, err := json.Marshal(meta)
	if err != nil {
		return fmt.Sprintf(`{"ideType":"%s","ideVersion":"%s","pluginVersion":"%s","platform":"%s"}`,
			meta.IdeType, meta.IdeVersion, meta.PluginVersion, meta.Platform)
	}
	return string(raw)
}

func ClientMetadataForProfile(ideVersion, platform string) string {
	if strings.TrimSpace(ideVersion) == "" {
		ideVersion = CurrentStartupIDEVersion()
	}
	if normalizeStartupPlatform(platform) == "" {
		platform = CurrentStartupPlatform()
	} else {
		platform = normalizeStartupPlatform(platform)
	}
	meta := startupClientMetadata{
		IdeType:       StartupIdeType,
		IdeVersion:    ideVersion,
		PluginVersion: ideVersion,
		Platform:      platform,
	}
	raw, err := json.Marshal(meta)
	if err != nil {
		return fmt.Sprintf(`{"ideType":"%s","ideVersion":"%s","pluginVersion":"%s","platform":"%s"}`,
			meta.IdeType, meta.IdeVersion, meta.PluginVersion, meta.Platform)
	}
	return string(raw)
}

func StartupRequestMetadata(includePlatform bool) map[string]string {
	return StartupRequestMetadataForProfile(CurrentStartupIDEVersion(), CurrentStartupPlatform(), includePlatform)
}

func StartupRequestMetadataForProfile(ideVersion, platform string, includePlatform bool) map[string]string {
	if strings.TrimSpace(ideVersion) == "" {
		ideVersion = CurrentStartupIDEVersion()
	}
	normalizedPlatform := normalizeStartupPlatform(platform)
	if normalizedPlatform == "" {
		normalizedPlatform = CurrentStartupPlatform()
	}
	metadata := map[string]string{
		"ide_type":    StartupIdeType,
		"ide_version": ideVersion,
		"ide_name":    StartupIDEName,
	}
	if includePlatform {
		metadata["platform"] = normalizedPlatform
	}
	return metadata
}

func CurrentAPIUserAgent() string {
	osName, archName := startupOSArch(CurrentStartupPlatform())
	return fmt.Sprintf("antigravity/%s %s/%s", CurrentStartupIDEVersion(), osName, archName)
}

func APIUserAgentForProfile(ideVersion, platform string) string {
	if strings.TrimSpace(ideVersion) == "" {
		ideVersion = CurrentStartupIDEVersion()
	}
	osName, archName := startupOSArch(platform)
	return fmt.Sprintf("antigravity/%s %s/%s", ideVersion, osName, archName)
}

func CurrentCoreUserAgent() string {
	version := CurrentCoreMetadataVersion()
	osName, archName := startupOSArch(CurrentStartupPlatform())
	return fmt.Sprintf("antigravity/%s %s/%s", version, osName, archName)
}

func detectStartupPlatform() string {
	switch runtime.GOOS {
	case "darwin":
		if runtime.GOARCH == "arm64" {
			return "DARWIN_ARM64"
		}
		return "DARWIN_AMD64"
	case "linux":
		if runtime.GOARCH == "arm64" {
			return "LINUX_ARM64"
		}
		return "LINUX_AMD64"
	case "windows":
		return "WINDOWS_AMD64"
	default:
		return defaultStartupPlatform
	}
}

func normalizeStartupPlatform(raw string) string {
	normalized := strings.ToUpper(strings.TrimSpace(raw))
	if normalized == "" {
		return ""
	}
	normalized = strings.NewReplacer("-", "_", "/", "_", " ", "_").Replace(normalized)
	switch normalized {
	case "DARWIN_AMD64", "DARWIN_X64", "DARWIN_X86_64", "MAC_AMD64", "MACOS_AMD64", "OSX_AMD64":
		return "DARWIN_AMD64"
	case "DARWIN_ARM64", "MAC_ARM64", "MACOS_ARM64", "OSX_ARM64", "DARWIN_AARCH64":
		return "DARWIN_ARM64"
	case "LINUX_AMD64", "LINUX_X64", "LINUX_X86_64":
		return "LINUX_AMD64"
	case "LINUX_ARM64", "LINUX_AARCH64":
		return "LINUX_ARM64"
	case "WINDOWS_AMD64", "WINDOWS_X64", "WIN_X64", "WIN32_X64":
		return "WINDOWS_AMD64"
	default:
		return ""
	}
}

func CurrentStartupOSArch() (string, string) {
	return startupOSArch(CurrentStartupPlatform())
}

func startupOSArch(platform string) (string, string) {
	switch normalizeStartupPlatform(platform) {
	case "DARWIN_AMD64":
		return "darwin", "amd64"
	case "DARWIN_ARM64":
		return "darwin", "arm64"
	case "LINUX_AMD64":
		return "linux", "amd64"
	case "LINUX_ARM64":
		return "linux", "arm64"
	case "WINDOWS_AMD64":
		return "windows", "amd64"
	default:
		return "darwin", "arm64"
	}
}

func StartupIDEVersionFromMetadata(metadata map[string]any) string {
	if metadata != nil {
		for _, key := range []string{"ide_version", "startup_ide_version"} {
			if value := metadataStringValue(metadata[key]); value != "" {
				return value
			}
		}
	}
	return CurrentStartupIDEVersion()
}

func StartupPlatformFromMetadata(metadata map[string]any) string {
	if metadata != nil {
		for _, key := range []string{"startup_platform", "platform"} {
			if normalized := normalizeStartupPlatform(metadataStringValue(metadata[key])); normalized != "" {
				return normalized
			}
		}
		osName := strings.ToLower(metadataStringValue(metadata["os"]))
		hardware := strings.ToLower(metadataStringValue(metadata["hardware"]))
		switch {
		case (osName == "darwin" || osName == "mac" || osName == "macos") && (hardware == "arm64" || hardware == "aarch64"):
			return "DARWIN_ARM64"
		case (osName == "darwin" || osName == "mac" || osName == "macos") && (hardware == "amd64" || hardware == "x64" || hardware == "x86_64"):
			return "DARWIN_AMD64"
		case osName == "linux" && (hardware == "arm64" || hardware == "aarch64"):
			return "LINUX_ARM64"
		case osName == "linux" && (hardware == "amd64" || hardware == "x64" || hardware == "x86_64"):
			return "LINUX_AMD64"
		case osName == "windows":
			return "WINDOWS_AMD64"
		}
	}
	return CurrentStartupPlatform()
}
