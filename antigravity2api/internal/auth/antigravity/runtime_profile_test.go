package antigravity

import (
	"strings"
	"testing"
)

func TestCurrentStartupIDEVersion_UsesEnvOverride(t *testing.T) {
	t.Setenv(AntigravityIDEVersionEnvVar, "9.9.9")
	t.Setenv(AntigravityMetadataVersionEnvVar, "8.8.8")

	if got := CurrentStartupIDEVersion(); got != "9.9.9" {
		t.Fatalf("CurrentStartupIDEVersion() = %q, want 9.9.9", got)
	}
	if got := CurrentCoreMetadataVersion(); got != "8.8.8" {
		t.Fatalf("CurrentCoreMetadataVersion() = %q, want 8.8.8", got)
	}
	if got := CurrentCoreUserAgent(); !strings.Contains(got, "antigravity/8.8.8") {
		t.Fatalf("CurrentCoreUserAgent() = %q, want version override", got)
	}
}

func TestCurrentStartupPlatform_UsesEnvOverride(t *testing.T) {
	t.Setenv(AntigravityPlatformEnvVar, "linux/amd64")

	if got := CurrentStartupPlatform(); got != "LINUX_AMD64" {
		t.Fatalf("CurrentStartupPlatform() = %q, want LINUX_AMD64", got)
	}
	if got := CurrentClientMetadata(); !strings.Contains(got, `"platform":"LINUX_AMD64"`) {
		t.Fatalf("CurrentClientMetadata() = %q, want LINUX_AMD64", got)
	}
	if got := CurrentAPIUserAgent(); !strings.Contains(got, " linux/amd64") {
		t.Fatalf("CurrentAPIUserAgent() = %q, want linux/amd64", got)
	}
}
