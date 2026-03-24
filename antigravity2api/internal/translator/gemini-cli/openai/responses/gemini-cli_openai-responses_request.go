package responses

import (
	antigravitygemini "github.com/router-for-me/antigravity2api/internal/translator/antigravity/gemini"
	geminiresponses "github.com/router-for-me/antigravity2api/internal/translator/gemini/openai/responses"
)

func ConvertOpenAIResponsesRequestToGeminiCLI(modelName string, inputRawJSON []byte, stream bool) []byte {
	rawJSON := geminiresponses.ConvertOpenAIResponsesRequestToGemini(modelName, inputRawJSON, stream)
	return antigravitygemini.ConvertGeminiRequestToAntigravity(modelName, rawJSON, stream)
}
