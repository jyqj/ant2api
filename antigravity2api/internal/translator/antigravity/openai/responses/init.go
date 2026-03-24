package responses

import (
	. "github.com/router-for-me/antigravity2api/internal/constant"
	"github.com/router-for-me/antigravity2api/internal/interfaces"
	"github.com/router-for-me/antigravity2api/internal/translator/translator"
)

func init() {
	translator.Register(
		OpenaiResponse,
		Antigravity,
		ConvertOpenAIResponsesRequestToAntigravity,
		interfaces.TranslateResponse{
			Stream:    ConvertAntigravityResponseToOpenAIResponses,
			NonStream: ConvertAntigravityResponseToOpenAIResponsesNonStream,
		},
	)
}
