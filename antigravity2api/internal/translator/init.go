package translator

import (
	_ "github.com/router-for-me/antigravity2api/internal/translator/antigravity/claude"
	_ "github.com/router-for-me/antigravity2api/internal/translator/antigravity/gemini"
	_ "github.com/router-for-me/antigravity2api/internal/translator/antigravity/openai/chat-completions"
	_ "github.com/router-for-me/antigravity2api/internal/translator/antigravity/openai/responses"
	_ "github.com/router-for-me/antigravity2api/internal/translator/gemini-cli/claude"
	_ "github.com/router-for-me/antigravity2api/internal/translator/gemini-cli/openai/chat-completions"
	_ "github.com/router-for-me/antigravity2api/internal/translator/gemini-cli/openai/responses"
)
