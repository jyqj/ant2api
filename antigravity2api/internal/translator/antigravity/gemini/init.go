package gemini

import (
	. "github.com/router-for-me/antigravity2api/internal/constant"
	"github.com/router-for-me/antigravity2api/internal/interfaces"
	"github.com/router-for-me/antigravity2api/internal/translator/translator"
)

func init() {
	translator.Register(
		Gemini,
		Antigravity,
		ConvertGeminiRequestToAntigravity,
		interfaces.TranslateResponse{
			Stream:     ConvertAntigravityResponseToGemini,
			NonStream:  ConvertAntigravityResponseToGeminiNonStream,
			TokenCount: GeminiTokenCount,
		},
	)
}
