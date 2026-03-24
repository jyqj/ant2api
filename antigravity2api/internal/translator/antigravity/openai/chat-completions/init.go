package chat_completions

import (
	. "github.com/router-for-me/antigravity2api/internal/constant"
	"github.com/router-for-me/antigravity2api/internal/interfaces"
	"github.com/router-for-me/antigravity2api/internal/translator/translator"
)

func init() {
	translator.Register(
		OpenAI,
		Antigravity,
		ConvertOpenAIRequestToAntigravity,
		interfaces.TranslateResponse{
			Stream:    ConvertAntigravityResponseToOpenAI,
			NonStream: ConvertAntigravityResponseToOpenAINonStream,
		},
	)
}
