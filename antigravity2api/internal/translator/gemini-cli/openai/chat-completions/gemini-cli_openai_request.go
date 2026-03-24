package chat_completions

import antigravityopenai "github.com/router-for-me/antigravity2api/internal/translator/antigravity/openai/chat-completions"

func ConvertOpenAIRequestToGeminiCLI(modelName string, inputRawJSON []byte, stream bool) []byte {
	return antigravityopenai.ConvertOpenAIRequestToAntigravity(modelName, inputRawJSON, stream)
}
