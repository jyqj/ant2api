package management

import (
	"testing"

	"github.com/router-for-me/antigravity2api/internal/config"
)

func TestDecodeMapOrItems_StringSlices(t *testing.T) {
	tests := []struct {
		name string
		body string
		want map[string][]string
	}{
		{
			name: "direct map",
			body: `{"claude":["a","b"]}`,
			want: map[string][]string{"claude": {"a", "b"}},
		},
		{
			name: "wrapped items",
			body: `{"items":{"claude":["a","b"]}}`,
			want: map[string][]string{"claude": {"a", "b"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decodeMapOrItems[[]string]([]byte(tt.body))
			if err != nil {
				t.Fatalf("decodeMapOrItems() error = %v", err)
			}
			if len(got) != len(tt.want) || len(got["claude"]) != len(tt.want["claude"]) {
				t.Fatalf("decodeMapOrItems() = %#v, want %#v", got, tt.want)
			}
			for i := range got["claude"] {
				if got["claude"][i] != tt.want["claude"][i] {
					t.Fatalf("decodeMapOrItems() = %#v, want %#v", got, tt.want)
				}
			}
		})
	}
}

func TestDecodeMapOrItems_OAuthModelAlias(t *testing.T) {
	body := `{"items":{"antigravity":[{"name":"gpt-5","alias":"g5"}]}}`
	got, err := decodeMapOrItems[[]config.OAuthModelAlias]([]byte(body))
	if err != nil {
		t.Fatalf("decodeMapOrItems() error = %v", err)
	}
	aliases := got["antigravity"]
	if len(aliases) != 1 {
		t.Fatalf("expected 1 alias, got %#v", got)
	}
	if aliases[0].Name != "gpt-5" || aliases[0].Alias != "g5" {
		t.Fatalf("unexpected alias = %#v", aliases[0])
	}
}

func TestNormalizedManagementKey(t *testing.T) {
	channel := "  Antigravity  "
	provider := "  Claude  "
	if got := normalizedManagementKey(&channel, &provider); got != "antigravity" {
		t.Fatalf("normalizedManagementKey() = %q, want %q", got, "antigravity")
	}

	blank := "   "
	if got := normalizedManagementKey(&blank, &provider); got != "claude" {
		t.Fatalf("normalizedManagementKey() fallback = %q, want %q", got, "claude")
	}
}
