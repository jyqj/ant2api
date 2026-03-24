package chat_completions

import (
	"context"

	antigravityopenai "github.com/router-for-me/antigravity2api/internal/translator/antigravity/openai/chat-completions"
)

func ConvertCliResponseToOpenAI(ctx context.Context, modelName string, originalRequestRawJSON, requestRawJSON, rawJSON []byte, param *any) []string {
	return antigravityopenai.ConvertAntigravityResponseToOpenAI(ctx, modelName, originalRequestRawJSON, requestRawJSON, rawJSON, param)
}

func ConvertCliResponseToOpenAINonStream(ctx context.Context, modelName string, originalRequestRawJSON, requestRawJSON, rawJSON []byte, param *any) string {
	return antigravityopenai.ConvertAntigravityResponseToOpenAINonStream(ctx, modelName, originalRequestRawJSON, requestRawJSON, rawJSON, param)
}
