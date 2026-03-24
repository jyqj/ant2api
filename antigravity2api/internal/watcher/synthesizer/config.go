package synthesizer

import (
	coreauth "github.com/router-for-me/antigravity2api/sdk/cliproxy/auth"
)

// ConfigSynthesizer generates Auth entries from configuration API keys.
type ConfigSynthesizer struct{}

// NewConfigSynthesizer creates a new ConfigSynthesizer instance.
func NewConfigSynthesizer() *ConfigSynthesizer {
	return &ConfigSynthesizer{}
}

// Synthesize generates Auth entries from config API keys.
func (s *ConfigSynthesizer) Synthesize(ctx *SynthesisContext) ([]*coreauth.Auth, error) {
	if ctx == nil || ctx.Config == nil {
		return nil, nil
	}
	return nil, nil
}
