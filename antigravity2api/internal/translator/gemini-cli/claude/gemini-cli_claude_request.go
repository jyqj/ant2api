package claude

import antigravityclaude "github.com/router-for-me/antigravity2api/internal/translator/antigravity/claude"

func ConvertClaudeRequestToCLI(modelName string, inputRawJSON []byte, stream bool) []byte {
	return antigravityclaude.ConvertClaudeRequestToAntigravity(modelName, inputRawJSON, stream)
}
