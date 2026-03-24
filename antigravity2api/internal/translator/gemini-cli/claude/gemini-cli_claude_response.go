package claude

import (
	"context"

	antigravityclaude "github.com/router-for-me/antigravity2api/internal/translator/antigravity/claude"
)

func ConvertGeminiCLIResponseToClaude(ctx context.Context, modelName string, originalRequestRawJSON, requestRawJSON, rawJSON []byte, param *any) []string {
	return antigravityclaude.ConvertAntigravityResponseToClaude(ctx, modelName, originalRequestRawJSON, requestRawJSON, rawJSON, param)
}

func ConvertGeminiCLIResponseToClaudeNonStream(ctx context.Context, modelName string, originalRequestRawJSON, requestRawJSON, rawJSON []byte, param *any) string {
	return antigravityclaude.ConvertAntigravityResponseToClaudeNonStream(ctx, modelName, originalRequestRawJSON, requestRawJSON, rawJSON, param)
}

func ClaudeTokenCount(ctx context.Context, count int64) string {
	return antigravityclaude.ClaudeTokenCount(ctx, count)
}
