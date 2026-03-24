package cmd

import (
	"context"
	"fmt"

	"github.com/router-for-me/antigravity2api/internal/config"
	sdkAuth "github.com/router-for-me/antigravity2api/sdk/auth"
	log "github.com/sirupsen/logrus"
)

func DoGeminiCLILogin(cfg *config.Config, options *LoginOptions) {
	if options == nil {
		options = &LoginOptions{}
	}

	manager := newAuthManager()
	authOpts := &sdkAuth.LoginOptions{
		NoBrowser:    options.NoBrowser,
		CallbackPort: options.CallbackPort,
		Metadata:     map[string]string{},
		Prompt:       options.Prompt,
	}
	record, savedPath, err := manager.Login(context.Background(), "gemini-cli", cfg, authOpts)
	if err != nil {
		log.Errorf("Gemini CLI authentication failed: %v", err)
		return
	}
	if savedPath != "" {
		fmt.Printf("Authentication saved to %s\n", savedPath)
	}
	if record != nil && record.Label != "" {
		fmt.Printf("Authenticated as %s\n", record.Label)
	}
	fmt.Println("Gemini CLI authentication successful!")
}
