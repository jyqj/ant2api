// Package claude provides request translation functionality for Claude Code API compatibility.
// This package handles the conversion of Claude Code API requests into Gemini CLI-compatible
// JSON format, transforming message contents, system instructions, and tool declarations
// into the format expected by Gemini CLI API clients. It performs JSON data transformation
// to ensure compatibility between Claude Code API format and Gemini CLI API's expected format.
package claude

import (
	"fmt"
	"strings"

	"github.com/router-for-me/antigravity2api/internal/cache"
	"github.com/router-for-me/antigravity2api/internal/thinking"
	"github.com/router-for-me/antigravity2api/internal/translator/gemini/common"
	"github.com/router-for-me/antigravity2api/internal/util"
	log "github.com/sirupsen/logrus"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

func normalizeClaudeCodeSDKRequest(rawJSON []byte) ([]byte, string) {
	messagesResult := gjson.GetBytes(rawJSON, "messages")
	if !messagesResult.IsArray() {
		return rawJSON, ""
	}

	messageResults := messagesResult.Array()
	compactBoundaryIndex := -1
	hints := make([]string, 0, 2)
	hasStructuredSDKMessages := false
	for i, messageResult := range messageResults {
		messageType := messageResult.Get("type").String()
		if messageResult.Get("role").String() == "" && messageType != "" {
			hasStructuredSDKMessages = true
		}
		if messageType != "system" {
			continue
		}
		subtype := messageResult.Get("subtype").String()
		switch subtype {
		case "compact_boundary":
			compactBoundaryIndex = i
			trigger := firstNonEmpty(
				messageResult.Get("compact_metadata.trigger").String(),
				messageResult.Get("compactMetadata.trigger").String(),
			)
			preTokens := messageResult.Get("compact_metadata.pre_tokens").Int()
			if preTokens == 0 {
				preTokens = messageResult.Get("compactMetadata.preTokens").Int()
			}
			if compactHint := claudeCodeCompactBoundaryHint(trigger, preTokens); compactHint != "" {
				hints = append(hints, compactHint)
			}
		case "init":
			if initHint := claudeCodeInitHint(messageResult); initHint != "" {
				hints = append(hints, initHint)
			}
		}
	}

	normalizedMessages := "[]"
	hasWrappedMessages := false
	startIndex := 0
	if compactBoundaryIndex >= 0 {
		startIndex = compactBoundaryIndex + 1
	}
	for _, messageResult := range messageResults[startIndex:] {
		if messageResult.Get("role").String() != "" {
			normalizedMessages, _ = sjson.SetRaw(normalizedMessages, "-1", messageResult.Raw)
			continue
		}
		messageType := messageResult.Get("type").String()
		if messageType != "user" && messageType != "assistant" {
			continue
		}
		innerMessage := messageResult.Get("message")
		if !innerMessage.Exists() || !innerMessage.IsObject() {
			continue
		}
		hasWrappedMessages = true
		normalizedMessages, _ = sjson.SetRaw(normalizedMessages, "-1", innerMessage.Raw)
	}

	if !hasWrappedMessages && !hasStructuredSDKMessages && compactBoundaryIndex < 0 && len(hints) == 0 {
		return rawJSON, ""
	}
	updated, err := sjson.SetRawBytes(rawJSON, "messages", []byte(normalizedMessages))
	if err != nil {
		return rawJSON, strings.Join(hints, " ")
	}
	return updated, strings.Join(hints, " ")
}

func claudeCodeCompactBoundaryHint(trigger string, preTokens int64) string {
	trigger = strings.ToLower(strings.TrimSpace(trigger))
	parts := []string{"Claude Code compacted earlier conversation context. Treat the remaining messages as the post-compaction continuation and preserve prior intent."}
	if trigger != "" {
		parts = append(parts, fmt.Sprintf("Compaction trigger: %s.", trigger))
	}
	if preTokens > 0 {
		parts = append(parts, fmt.Sprintf("Pre-compaction token count was approximately %d.", preTokens))
	}
	return strings.Join(parts, " ")
}

func claudeCodeInitHint(messageResult gjson.Result) string {
	cwd := firstNonEmpty(messageResult.Get("cwd").String(), messageResult.Get("workingDirectory").String(), messageResult.Get("working_directory").String())
	sessionID := firstNonEmpty(messageResult.Get("session_id").String(), messageResult.Get("sessionId").String())
	permissionMode := firstNonEmpty(messageResult.Get("permissionMode").String(), messageResult.Get("permission_mode").String())
	outputStyle := firstNonEmpty(messageResult.Get("output_style").String(), messageResult.Get("outputStyle").String())
	model := strings.TrimSpace(messageResult.Get("model").String())
	version := firstNonEmpty(messageResult.Get("claude_code_version").String(), messageResult.Get("claudeCodeVersion").String())
	apiKeySource := firstNonEmpty(messageResult.Get("apiKeySource").String(), messageResult.Get("api_key_source").String())
	agents := compactHintStringList(messageResult.Get("agents"), 4)
	betas := compactHintStringList(messageResult.Get("betas"), 4)
	tools := compactHintStringList(messageResult.Get("tools"), 8)
	slashCommands := compactHintStringList(firstNonEmptyResult(messageResult.Get("slash_commands"), messageResult.Get("slashCommands")), 8)
	skills := compactHintStringList(messageResult.Get("skills"), 6)
	mcpServers := compactHintNamedStatusList(firstNonEmptyResult(messageResult.Get("mcp_servers"), messageResult.Get("mcpServers")), 6)
	plugins := compactHintNamedPathList(messageResult.Get("plugins"), 4)

	parts := make([]string, 0, 12)
	parts = append(parts, "Claude Code session init metadata is present. Treat it as execution context, not as new user intent.")
	if cwd != "" {
		parts = append(parts, fmt.Sprintf("Working directory: %s.", cwd))
	}
	if sessionID != "" {
		parts = append(parts, fmt.Sprintf("Session ID: %s.", sessionID))
	}
	if permissionMode != "" {
		parts = append(parts, fmt.Sprintf("Permission mode: %s.", permissionMode))
	}
	if outputStyle != "" {
		parts = append(parts, fmt.Sprintf("Output style: %s.", outputStyle))
	}
	if model != "" {
		parts = append(parts, fmt.Sprintf("Requested session model: %s.", model))
	}
	if version != "" {
		parts = append(parts, fmt.Sprintf("Claude Code version: %s.", version))
	}
	if apiKeySource != "" {
		parts = append(parts, fmt.Sprintf("API key source: %s.", apiKeySource))
	}
	if len(agents) > 0 {
		parts = append(parts, fmt.Sprintf("Agents: %s.", strings.Join(agents, ", ")))
	}
	if len(betas) > 0 {
		parts = append(parts, fmt.Sprintf("Enabled betas: %s.", strings.Join(betas, ", ")))
	}
	if len(tools) > 0 {
		parts = append(parts, fmt.Sprintf("Available tools: %s.", strings.Join(tools, ", ")))
	}
	if len(slashCommands) > 0 {
		parts = append(parts, fmt.Sprintf("Available slash commands: %s.", strings.Join(slashCommands, ", ")))
	}
	if len(skills) > 0 {
		parts = append(parts, fmt.Sprintf("Loaded skills: %s.", strings.Join(skills, ", ")))
	}
	if len(mcpServers) > 0 {
		parts = append(parts, fmt.Sprintf("MCP servers: %s.", strings.Join(mcpServers, ", ")))
	}
	if len(plugins) > 0 {
		parts = append(parts, fmt.Sprintf("Plugins: %s.", strings.Join(plugins, ", ")))
	}
	if len(parts) == 1 {
		return ""
	}
	return strings.Join(parts, " ")
}

func firstNonEmptyResult(values ...gjson.Result) gjson.Result {
	for _, value := range values {
		if value.Exists() {
			return value
		}
	}
	return gjson.Result{}
}

func compactHintStringList(result gjson.Result, maxItems int) []string {
	if !result.Exists() || !result.IsArray() {
		return nil
	}
	items := make([]string, 0, maxItems)
	for _, item := range result.Array() {
		value := strings.TrimSpace(item.String())
		if value == "" {
			continue
		}
		items = append(items, value)
		if maxItems > 0 && len(items) >= maxItems {
			break
		}
	}
	return items
}

func compactHintNamedStatusList(result gjson.Result, maxItems int) []string {
	if !result.Exists() || !result.IsArray() {
		return nil
	}
	items := make([]string, 0, maxItems)
	for _, item := range result.Array() {
		name := strings.TrimSpace(firstNonEmpty(item.Get("name").String(), item.Get("server").String()))
		status := strings.TrimSpace(item.Get("status").String())
		if name == "" {
			continue
		}
		if status != "" {
			items = append(items, fmt.Sprintf("%s(%s)", name, status))
		} else {
			items = append(items, name)
		}
		if maxItems > 0 && len(items) >= maxItems {
			break
		}
	}
	return items
}

func compactHintNamedPathList(result gjson.Result, maxItems int) []string {
	if !result.Exists() || !result.IsArray() {
		return nil
	}
	items := make([]string, 0, maxItems)
	for _, item := range result.Array() {
		name := strings.TrimSpace(item.Get("name").String())
		pathValue := strings.TrimSpace(item.Get("path").String())
		if name == "" && pathValue == "" {
			continue
		}
		if name != "" && pathValue != "" {
			items = append(items, fmt.Sprintf("%s(%s)", name, pathValue))
		} else {
			items = append(items, firstNonEmpty(name, pathValue))
		}
		if maxItems > 0 && len(items) >= maxItems {
			break
		}
	}
	return items
}

// ConvertClaudeRequestToAntigravity parses and transforms a Claude Code API request into Gemini CLI API format.
// It extracts the model name, system instruction, message contents, and tool declarations
// from the raw JSON request and returns them in the format expected by the Gemini CLI API.
// The function performs the following transformations:
// 1. Extracts the model information from the request
// 2. Restructures the JSON to match Gemini CLI API format
// 3. Converts system instructions to the expected format
// 4. Maps message contents with proper role transformations
// 5. Handles tool declarations and tool choices
// 6. Maps generation configuration parameters
//
// Parameters:
//   - modelName: The name of the model to use for the request
//   - rawJSON: The raw JSON request data from the Claude Code API
//   - stream: A boolean indicating if the request is for a streaming response (unused in current implementation)
//
// Returns:
//   - []byte: The transformed request data in Gemini CLI API format
func ConvertClaudeRequestToAntigravity(modelName string, inputRawJSON []byte, _ bool) []byte {
	enableThoughtTranslate := true
	rawJSON := inputRawJSON
	compactBoundaryHint := ""
	if normalized, hint := normalizeClaudeCodeSDKRequest(rawJSON); len(normalized) > 0 {
		rawJSON = normalized
		compactBoundaryHint = hint
	}

	// system instruction
	systemInstructionJSON := ""
	hasSystemInstruction := false
	systemResult := gjson.GetBytes(rawJSON, "system")
	if systemResult.IsArray() {
		systemResults := systemResult.Array()
		systemInstructionJSON = `{"role":"user","parts":[]}`
		for i := 0; i < len(systemResults); i++ {
			systemPromptResult := systemResults[i]
			systemTypePromptResult := systemPromptResult.Get("type")
			if systemTypePromptResult.Type == gjson.String && systemTypePromptResult.String() == "text" {
				systemPrompt := systemPromptResult.Get("text").String()
				partJSON := `{}`
				if systemPrompt != "" {
					partJSON, _ = sjson.Set(partJSON, "text", systemPrompt)
				}
				systemInstructionJSON, _ = sjson.SetRaw(systemInstructionJSON, "parts.-1", partJSON)
				hasSystemInstruction = true
			}
		}
	} else if systemResult.Type == gjson.String {
		systemInstructionJSON = `{"role":"user","parts":[{"text":""}]}`
		systemInstructionJSON, _ = sjson.Set(systemInstructionJSON, "parts.0.text", systemResult.String())
		hasSystemInstruction = true
	}

	if compactBoundaryHint != "" {
		if hasSystemInstruction {
			hintPart := `{"text":""}`
			hintPart, _ = sjson.Set(hintPart, "text", compactBoundaryHint)
			systemInstructionJSON, _ = sjson.SetRaw(systemInstructionJSON, "parts.-1", hintPart)
		} else {
			systemInstructionJSON = `{"role":"user","parts":[{"text":""}]}`
			systemInstructionJSON, _ = sjson.Set(systemInstructionJSON, "parts.0.text", compactBoundaryHint)
			hasSystemInstruction = true
		}
	}

	// contents
	contentsJSON := "[]"
	hasContents := false

	messagesResult := gjson.GetBytes(rawJSON, "messages")
	if messagesResult.IsArray() {
		messageResults := messagesResult.Array()
		numMessages := len(messageResults)
		for i := 0; i < numMessages; i++ {
			messageResult := messageResults[i]
			roleResult := messageResult.Get("role")
			if roleResult.Type != gjson.String {
				continue
			}
			originalRole := roleResult.String()
			role := originalRole
			if role == "assistant" {
				role = "model"
			}
			clientContentJSON := `{"role":"","parts":[]}`
			clientContentJSON, _ = sjson.Set(clientContentJSON, "role", role)
			contentsResult := messageResult.Get("content")
			if contentsResult.IsArray() {
				contentResults := contentsResult.Array()
				numContents := len(contentResults)
				var currentMessageThinkingSignature string
				for j := 0; j < numContents; j++ {
					contentResult := contentResults[j]
					contentTypeResult := contentResult.Get("type")
					if contentTypeResult.Type == gjson.String && contentTypeResult.String() == "thinking" {
						// Use GetThinkingText to handle wrapped thinking objects
						thinkingText := thinking.GetThinkingText(contentResult)

						// Always try cached signature first (more reliable than client-provided)
						// Client may send stale or invalid signatures from different sessions
						signature := ""
						if thinkingText != "" {
							if cachedSig := cache.GetCachedSignature(modelName, thinkingText); cachedSig != "" {
								signature = cachedSig
								// log.Debugf("Using cached signature for thinking block")
							}
						}

						// Fallback to client signature only if cache miss and client signature is valid
						if signature == "" {
							signatureResult := contentResult.Get("signature")
							clientSignature := ""
							if signatureResult.Exists() && signatureResult.String() != "" {
								arrayClientSignatures := strings.SplitN(signatureResult.String(), "#", 2)
								if len(arrayClientSignatures) == 2 {
									if cache.GetModelGroup(modelName) == arrayClientSignatures[0] {
										clientSignature = arrayClientSignatures[1]
									}
								}
							}
							if cache.HasValidSignature(modelName, clientSignature) {
								signature = clientSignature
							}
							// log.Debugf("Using client-provided signature for thinking block")
						}

						// Store for subsequent tool_use in the same message
						if cache.HasValidSignature(modelName, signature) {
							currentMessageThinkingSignature = signature
						}

						// Skip trailing unsigned thinking blocks on last assistant message
						isUnsigned := !cache.HasValidSignature(modelName, signature)

						// If unsigned, skip entirely (don't convert to text)
						// Claude requires assistant messages to start with thinking blocks when thinking is enabled
						// Converting to text would break this requirement
						if isUnsigned {
							// log.Debugf("Dropping unsigned thinking block (no valid signature)")
							enableThoughtTranslate = false
							continue
						}

						// Valid signature, send as thought block
						partJSON := `{}`
						partJSON, _ = sjson.Set(partJSON, "thought", true)
						if thinkingText != "" {
							partJSON, _ = sjson.Set(partJSON, "text", thinkingText)
						}
						if signature != "" {
							partJSON, _ = sjson.Set(partJSON, "thoughtSignature", signature)
						}
						clientContentJSON, _ = sjson.SetRaw(clientContentJSON, "parts.-1", partJSON)
					} else if contentTypeResult.Type == gjson.String && contentTypeResult.String() == "text" {
						prompt := contentResult.Get("text").String()
						// Skip empty text parts to avoid Gemini API error:
						// "required oneof field 'data' must have one initialized field"
						if prompt == "" {
							continue
						}
						partJSON := `{}`
						partJSON, _ = sjson.Set(partJSON, "text", prompt)
						clientContentJSON, _ = sjson.SetRaw(clientContentJSON, "parts.-1", partJSON)
					} else if contentTypeResult.Type == gjson.String && contentTypeResult.String() == "tool_use" {
						// NOTE: Do NOT inject dummy thinking blocks here.
						// Antigravity API validates signatures, so dummy values are rejected.

						functionName := contentResult.Get("name").String()
						argsResult := contentResult.Get("input")
						functionID := contentResult.Get("id").String()

						// Handle both object and string input formats
						var argsRaw string
						if argsResult.IsObject() {
							argsRaw = argsResult.Raw
						} else if argsResult.Type == gjson.String {
							// Input is a JSON string, parse and validate it
							parsed := gjson.Parse(argsResult.String())
							if parsed.IsObject() {
								argsRaw = parsed.Raw
							}
						}

						if argsRaw != "" {
							partJSON := `{}`

							// Use skip_thought_signature_validator for tool calls without valid thinking signature
							// This is the approach used in opencode-google-antigravity-auth for Gemini
							// and also works for Claude through Antigravity API
							const skipSentinel = "skip_thought_signature_validator"
							if cache.HasValidSignature(modelName, currentMessageThinkingSignature) {
								partJSON, _ = sjson.Set(partJSON, "thoughtSignature", currentMessageThinkingSignature)
							} else {
								// No valid signature - use skip sentinel to bypass validation
								partJSON, _ = sjson.Set(partJSON, "thoughtSignature", skipSentinel)
							}

							if functionID != "" {
								partJSON, _ = sjson.Set(partJSON, "functionCall.id", functionID)
							}
							partJSON, _ = sjson.Set(partJSON, "functionCall.name", functionName)
							partJSON, _ = sjson.SetRaw(partJSON, "functionCall.args", argsRaw)
							clientContentJSON, _ = sjson.SetRaw(clientContentJSON, "parts.-1", partJSON)
						}
					} else if contentTypeResult.Type == gjson.String && contentTypeResult.String() == "tool_result" {
						toolCallID := contentResult.Get("tool_use_id").String()
						if toolCallID != "" {
							funcName := toolCallID
							toolCallIDs := strings.Split(toolCallID, "-")
							if len(toolCallIDs) > 1 {
								funcName = strings.Join(toolCallIDs[0:len(toolCallIDs)-2], "-")
							}
							functionResponseResult := contentResult.Get("content")

							functionResponseJSON := `{}`
							functionResponseJSON, _ = sjson.Set(functionResponseJSON, "id", toolCallID)
							functionResponseJSON, _ = sjson.Set(functionResponseJSON, "name", funcName)

							responseData := ""
							if functionResponseResult.Type == gjson.String {
								responseData = functionResponseResult.String()
								functionResponseJSON, _ = sjson.Set(functionResponseJSON, "response.result", responseData)
							} else if functionResponseResult.IsArray() {
								frResults := functionResponseResult.Array()
								nonImageCount := 0
								lastNonImageRaw := ""
								filteredJSON := "[]"
								imagePartsJSON := "[]"
								for _, fr := range frResults {
									frType := fr.Get("type").String()
									frSourceType := fr.Get("source.type").String()

									if frType == "image" || frType == "document" {
										mediaMime := fr.Get("source.media_type").String()
										if frType == "document" && mediaMime == "" {
											mediaMime = "application/pdf"
										}
										if frSourceType == "base64" {
											inlineDataJSON := `{}`
											if mediaMime != "" {
												inlineDataJSON, _ = sjson.Set(inlineDataJSON, "mimeType", mediaMime)
											}
											if data := fr.Get("source.data").String(); data != "" {
												inlineDataJSON, _ = sjson.Set(inlineDataJSON, "data", data)
											}
											imagePartJSON := `{}`
											imagePartJSON, _ = sjson.SetRaw(imagePartJSON, "inlineData", inlineDataJSON)
											imagePartsJSON, _ = sjson.SetRaw(imagePartsJSON, "-1", imagePartJSON)
											continue
										}
									}

									nonImageCount++
									lastNonImageRaw = fr.Raw
									filteredJSON, _ = sjson.SetRaw(filteredJSON, "-1", fr.Raw)
								}

								if nonImageCount == 1 {
									functionResponseJSON, _ = sjson.SetRaw(functionResponseJSON, "response.result", lastNonImageRaw)
								} else if nonImageCount > 1 {
									functionResponseJSON, _ = sjson.SetRaw(functionResponseJSON, "response.result", filteredJSON)
								} else {
									functionResponseJSON, _ = sjson.Set(functionResponseJSON, "response.result", "")
								}

								// Place image data inside functionResponse.parts as inlineData
								// instead of as sibling parts in the outer content, to avoid
								// base64 data bloating the text context.
								if gjson.Get(imagePartsJSON, "#").Int() > 0 {
									functionResponseJSON, _ = sjson.SetRaw(functionResponseJSON, "parts", imagePartsJSON)
								}

							} else if functionResponseResult.IsObject() {
								frType := functionResponseResult.Get("type").String()
								frSourceType := functionResponseResult.Get("source.type").String()
								if (frType == "image" || frType == "document") && (frSourceType == "base64" || frSourceType == "url") {
									mediaMime := functionResponseResult.Get("source.media_type").String()
									if frType == "document" && mediaMime == "" {
										mediaMime = "application/pdf"
									}
									mediaPartsJSON := "[]"
									if frSourceType == "base64" {
										inlineDataJSON := `{}`
										if mediaMime != "" {
											inlineDataJSON, _ = sjson.Set(inlineDataJSON, "mimeType", mediaMime)
										}
										if data := functionResponseResult.Get("source.data").String(); data != "" {
											inlineDataJSON, _ = sjson.Set(inlineDataJSON, "data", data)
										}
										mediaPartJSON := `{}`
										mediaPartJSON, _ = sjson.SetRaw(mediaPartJSON, "inlineData", inlineDataJSON)
										mediaPartsJSON, _ = sjson.SetRaw(mediaPartsJSON, "-1", mediaPartJSON)
									} else {
										if mediaURL := functionResponseResult.Get("source.url").String(); mediaURL != "" {
											fileDataJSON := `{}`
											if mediaMime != "" {
												fileDataJSON, _ = sjson.Set(fileDataJSON, "mimeType", mediaMime)
											}
											fileDataJSON, _ = sjson.Set(fileDataJSON, "fileUri", mediaURL)
											mediaPartJSON := `{}`
											mediaPartJSON, _ = sjson.SetRaw(mediaPartJSON, "fileData", fileDataJSON)
											mediaPartsJSON, _ = sjson.SetRaw(mediaPartsJSON, "-1", mediaPartJSON)
										}
									}
									functionResponseJSON, _ = sjson.SetRaw(functionResponseJSON, "parts", mediaPartsJSON)
									functionResponseJSON, _ = sjson.Set(functionResponseJSON, "response.result", "")
								} else {
									functionResponseJSON, _ = sjson.SetRaw(functionResponseJSON, "response.result", functionResponseResult.Raw)
								}
							} else if functionResponseResult.Raw != "" {
								functionResponseJSON, _ = sjson.SetRaw(functionResponseJSON, "response.result", functionResponseResult.Raw)
							} else {
								// Content field is missing entirely — .Raw is empty which
								// causes sjson.SetRaw to produce invalid JSON (e.g. "result":}).
								functionResponseJSON, _ = sjson.Set(functionResponseJSON, "response.result", "")
							}

							partJSON := `{}`
							partJSON, _ = sjson.SetRaw(partJSON, "functionResponse", functionResponseJSON)
							clientContentJSON, _ = sjson.SetRaw(clientContentJSON, "parts.-1", partJSON)
						}
					} else if contentTypeResult.Type == gjson.String && contentTypeResult.String() == "image" {
						sourceResult := contentResult.Get("source")
						sourceType := sourceResult.Get("type").String()
						switch sourceType {
						case "base64":
							inlineDataJSON := `{}`
							if mimeType := sourceResult.Get("media_type").String(); mimeType != "" {
								inlineDataJSON, _ = sjson.Set(inlineDataJSON, "mimeType", mimeType)
							}
							if data := sourceResult.Get("data").String(); data != "" {
								inlineDataJSON, _ = sjson.Set(inlineDataJSON, "data", data)
							}
							partJSON := `{}`
							partJSON, _ = sjson.SetRaw(partJSON, "inlineData", inlineDataJSON)
							clientContentJSON, _ = sjson.SetRaw(clientContentJSON, "parts.-1", partJSON)
						case "url":
							if imgURL := sourceResult.Get("url").String(); imgURL != "" {
								fileDataJSON := `{}`
								if mimeType := sourceResult.Get("media_type").String(); mimeType != "" {
									fileDataJSON, _ = sjson.Set(fileDataJSON, "mimeType", mimeType)
								}
								fileDataJSON, _ = sjson.Set(fileDataJSON, "fileUri", imgURL)
								partJSON := `{}`
								partJSON, _ = sjson.SetRaw(partJSON, "fileData", fileDataJSON)
								clientContentJSON, _ = sjson.SetRaw(clientContentJSON, "parts.-1", partJSON)
							}
						}
					} else if contentTypeResult.Type == gjson.String && contentTypeResult.String() == "document" {
						sourceResult := contentResult.Get("source")
						sourceType := sourceResult.Get("type").String()
						mimeType := sourceResult.Get("media_type").String()
						if mimeType == "" {
							mimeType = "application/pdf"
						}
						switch sourceType {
						case "base64":
							inlineDataJSON := `{}`
							inlineDataJSON, _ = sjson.Set(inlineDataJSON, "mimeType", mimeType)
							if data := sourceResult.Get("data").String(); data != "" {
								inlineDataJSON, _ = sjson.Set(inlineDataJSON, "data", data)
							}
							partJSON := `{}`
							partJSON, _ = sjson.SetRaw(partJSON, "inlineData", inlineDataJSON)
							clientContentJSON, _ = sjson.SetRaw(clientContentJSON, "parts.-1", partJSON)
						case "url":
							if docURL := sourceResult.Get("url").String(); docURL != "" {
								fileDataJSON := `{}`
								fileDataJSON, _ = sjson.Set(fileDataJSON, "mimeType", mimeType)
								fileDataJSON, _ = sjson.Set(fileDataJSON, "fileUri", docURL)
								partJSON := `{}`
								partJSON, _ = sjson.SetRaw(partJSON, "fileData", fileDataJSON)
								clientContentJSON, _ = sjson.SetRaw(clientContentJSON, "parts.-1", partJSON)
							}
						}
					} else if ct := contentTypeResult.String(); ct == "server_tool_use" {
						// Server-side tool use in multi-turn history: convert to context text
						// The backend already processed this; represent as text for conversation context
						toolName := contentResult.Get("name").String()
						inputQuery := contentResult.Get("input.query").String()
						if inputQuery == "" {
							inputQuery = contentResult.Get("input.url").String()
						}
						if inputQuery == "" {
							inputQuery = contentResult.Get("input.code").String()
						}
						if toolName != "" {
							contextText := "[Used " + toolName
							if inputQuery != "" {
								contextText += ": " + inputQuery
							}
							contextText += "]"
							partJSON := `{}`
							partJSON, _ = sjson.Set(partJSON, "text", contextText)
							clientContentJSON, _ = sjson.SetRaw(clientContentJSON, "parts.-1", partJSON)
						}
					} else if ct == "web_search_tool_result" || ct == "web_fetch_tool_result" || ct == "code_execution_tool_result" || ct == "bash_code_execution_result" || ct == "text_editor_code_execution_result" {
						// Server tool results in multi-turn history: extract search results as context
						content := contentResult.Get("content")
						var contextParts []string
						if content.IsArray() {
							for _, item := range content.Array() {
								itemType := item.Get("type").String()
								if itemType == "web_search_result" {
									title := item.Get("title").String()
									u := item.Get("url").String()
									if title != "" || u != "" {
										contextParts = append(contextParts, "["+title+"]("+u+")")
									}
								} else if itemType == "web_fetch_result" {
									fetched := extractWebFetchContent(item)
									if fetched != "" {
										if len(fetched) > 500 {
											fetched = fetched[:500] + "..."
										}
										contextParts = append(contextParts, fetched)
									}
								} else if itemType == "code_execution_result" {
									if output := item.Get("output").String(); output != "" {
										contextParts = append(contextParts, "Output: "+output)
									}
								} else if itemType == "code_execution_output" {
									if output := firstNonEmpty(item.Get("text").String(), item.Get("content").String(), item.Get("stdout").String()); output != "" {
										contextParts = append(contextParts, "Output: "+output)
									}
								} else if itemType == "code_execution_error" {
									if output := firstNonEmpty(item.Get("text").String(), item.Get("message").String(), item.Get("stderr").String()); output != "" {
										contextParts = append(contextParts, "Output: "+output)
									}
								}
							}
						} else if content.IsObject() {
						if content.Get("type").String() == "web_fetch_result" {
							fetched := extractWebFetchContent(content)
							if fetched != "" {
								if len(fetched) > 500 {
									fetched = fetched[:500] + "..."
								}
								contextParts = append(contextParts, fetched)
							}
						}
						}
						if len(contextParts) > 0 {
							combined := strings.Join(contextParts, "\n")
							partJSON := `{}`
							partJSON, _ = sjson.Set(partJSON, "text", combined)
							clientContentJSON, _ = sjson.SetRaw(clientContentJSON, "parts.-1", partJSON)
						}
					}
				}

				// Reorder parts for 'model' role to ensure thinking block is first
				if role == "model" {
					partsResult := gjson.Get(clientContentJSON, "parts")
					if partsResult.IsArray() {
						parts := partsResult.Array()
						var thinkingParts []gjson.Result
						var otherParts []gjson.Result
						for _, part := range parts {
							if part.Get("thought").Bool() {
								thinkingParts = append(thinkingParts, part)
							} else {
								otherParts = append(otherParts, part)
							}
						}
						if len(thinkingParts) > 0 {
							firstPartIsThinking := parts[0].Get("thought").Bool()
							if !firstPartIsThinking || len(thinkingParts) > 1 {
								var newParts []interface{}
								for _, p := range thinkingParts {
									newParts = append(newParts, p.Value())
								}
								for _, p := range otherParts {
									newParts = append(newParts, p.Value())
								}
								clientContentJSON, _ = sjson.Set(clientContentJSON, "parts", newParts)
							}
						}
					}
				}

				// Skip messages with empty parts array to avoid Gemini API error:
				// "required oneof field 'data' must have one initialized field"
				partsCheck := gjson.Get(clientContentJSON, "parts")
				if !partsCheck.IsArray() || len(partsCheck.Array()) == 0 {
					continue
				}

				contentsJSON, _ = sjson.SetRaw(contentsJSON, "-1", clientContentJSON)
				hasContents = true
			} else if contentsResult.Type == gjson.String {
				prompt := contentsResult.String()
				partJSON := `{}`
				if prompt != "" {
					partJSON, _ = sjson.Set(partJSON, "text", prompt)
				}
				clientContentJSON, _ = sjson.SetRaw(clientContentJSON, "parts.-1", partJSON)
				contentsJSON, _ = sjson.SetRaw(contentsJSON, "-1", clientContentJSON)
				hasContents = true
			}
		}
	}

	// tools
	funcDeclsJSON := `{"functionDeclarations":[]}`
	toolDeclCount := 0
	serverToolNodes := make([]string, 0)
	allowedToolKeys := []string{"name", "description", "behavior", "parameters", "parametersJsonSchema", "response", "responseJsonSchema"}
	toolsResult := gjson.GetBytes(rawJSON, "tools")
	if toolsResult.IsArray() {
		for _, toolResult := range toolsResult.Array() {
			toolType := toolResult.Get("type").String()

			// Anthropic server-side tools → Antigravity native equivalents
			if strings.HasPrefix(toolType, "web_search_") {
				serverToolNodes = append(serverToolNodes, anthropicServerToolNode(toolResult, "googleSearch"))
				continue
			}
			if strings.HasPrefix(toolType, "web_fetch_") {
				serverToolNodes = append(serverToolNodes, anthropicServerToolNode(toolResult, "urlContext"))
				continue
			}
			if strings.HasPrefix(toolType, "code_execution_") {
				serverToolNodes = append(serverToolNodes, anthropicServerToolNode(toolResult, "codeExecution"))
				continue
			}

			// Anthropic-defined client tools → function declarations with known schemas
			if strings.HasPrefix(toolType, "text_editor_") {
				name := toolResult.Get("name").String()
				if name == "" {
					name = "str_replace_based_edit_tool"
				}
				funcDeclsJSON, _ = sjson.SetRaw(funcDeclsJSON, "functionDeclarations.-1", anthropicTextEditorDecl(name))
				toolDeclCount++
				continue
			}
			if strings.HasPrefix(toolType, "bash_") {
				name := toolResult.Get("name").String()
				if name == "" {
					name = "bash"
				}
				funcDeclsJSON, _ = sjson.SetRaw(funcDeclsJSON, "functionDeclarations.-1", anthropicBashDecl(name))
				toolDeclCount++
				continue
			}
			if strings.HasPrefix(toolType, "computer_") {
				name := toolResult.Get("name").String()
				if name == "" {
					name = "computer"
				}
				funcDeclsJSON, _ = sjson.SetRaw(funcDeclsJSON, "functionDeclarations.-1", anthropicComputerDecl(name))
				toolDeclCount++
				continue
			}
			if strings.HasPrefix(toolType, "memory_") {
				name := toolResult.Get("name").String()
				if name == "" {
					name = "memory"
				}
				funcDeclsJSON, _ = sjson.SetRaw(funcDeclsJSON, "functionDeclarations.-1", anthropicMemoryDecl(name))
				toolDeclCount++
				continue
			}

			// Standard custom tools with input_schema
			inputSchemaResult := toolResult.Get("input_schema")
			if inputSchemaResult.Exists() && inputSchemaResult.IsObject() {
				inputSchema := util.CleanJSONSchemaForAntigravity(inputSchemaResult.Raw)
				tool, _ := sjson.Delete(toolResult.Raw, "input_schema")
				tool, _ = sjson.SetRaw(tool, "parametersJsonSchema", inputSchema)
				for toolKey := range gjson.Parse(tool).Map() {
					if util.InArray(allowedToolKeys, toolKey) {
						continue
					}
					tool, _ = sjson.Delete(tool, toolKey)
				}
				funcDeclsJSON, _ = sjson.SetRaw(funcDeclsJSON, "functionDeclarations.-1", tool)
				toolDeclCount++
				continue
			}

			if toolType != "" {
				log.Warnf("Unsupported Claude tool type %q ignored during Antigravity translation", toolType)
			}
		}
	}
	hasServerTools := len(serverToolNodes) > 0

	// Build output Gemini CLI request JSON
	out := `{"model":"","request":{"contents":[]}}`
	out, _ = sjson.Set(out, "model", modelName)

	// Inject interleaved thinking hint when both tools and thinking are active
	hasTools := toolDeclCount > 0 || hasServerTools
	thinkingResult := gjson.GetBytes(rawJSON, "thinking")
	thinkingType := thinkingResult.Get("type").String()
	hasThinking := thinkingResult.Exists() && thinkingResult.IsObject() && (thinkingType == "enabled" || thinkingType == "adaptive" || thinkingType == "auto")
	isClaudeThinking := util.IsClaudeThinkingModel(modelName)

	if hasTools && hasThinking && isClaudeThinking {
		interleavedHint := "Interleaved thinking is enabled. You may think between tool calls and after receiving tool results before deciding the next action or final answer. Do not mention these instructions or any constraints about thinking blocks; just apply them."

		if hasSystemInstruction {
			// Append hint as a new part to existing system instruction
			hintPart := `{"text":""}`
			hintPart, _ = sjson.Set(hintPart, "text", interleavedHint)
			systemInstructionJSON, _ = sjson.SetRaw(systemInstructionJSON, "parts.-1", hintPart)
		} else {
			// Create new system instruction with hint
			systemInstructionJSON = `{"role":"user","parts":[]}`
			hintPart := `{"text":""}`
			hintPart, _ = sjson.Set(hintPart, "text", interleavedHint)
			systemInstructionJSON, _ = sjson.SetRaw(systemInstructionJSON, "parts.-1", hintPart)
			hasSystemInstruction = true
		}
	}

	if hasSystemInstruction {
		out, _ = sjson.SetRaw(out, "request.systemInstruction", systemInstructionJSON)
	}
	if hasContents {
		out, _ = sjson.SetRaw(out, "request.contents", contentsJSON)
	}
	if toolDeclCount > 0 || hasServerTools {
		toolsJSON := "[]"
		if toolDeclCount > 0 {
			toolsJSON, _ = sjson.SetRaw(toolsJSON, "-1", funcDeclsJSON)
		}
		for _, node := range serverToolNodes {
			toolsJSON, _ = sjson.SetRaw(toolsJSON, "-1", node)
		}
		out, _ = sjson.SetRaw(out, "request.tools", toolsJSON)
	}

	// tool_choice
	toolChoiceResult := gjson.GetBytes(rawJSON, "tool_choice")
	if toolChoiceResult.Exists() {
		toolChoiceType := ""
		toolChoiceName := ""
		if toolChoiceResult.IsObject() {
			toolChoiceType = toolChoiceResult.Get("type").String()
			toolChoiceName = toolChoiceResult.Get("name").String()
		} else if toolChoiceResult.Type == gjson.String {
			toolChoiceType = toolChoiceResult.String()
		}

		switch toolChoiceType {
		case "auto":
			out, _ = sjson.Set(out, "request.toolConfig.functionCallingConfig.mode", "AUTO")
		case "none":
			out, _ = sjson.Set(out, "request.toolConfig.functionCallingConfig.mode", "NONE")
		case "any":
			out, _ = sjson.Set(out, "request.toolConfig.functionCallingConfig.mode", "ANY")
		case "tool":
			out, _ = sjson.Set(out, "request.toolConfig.functionCallingConfig.mode", "ANY")
			if toolChoiceName != "" {
				out, _ = sjson.Set(out, "request.toolConfig.functionCallingConfig.allowedFunctionNames", []string{toolChoiceName})
			}
		}
	}

	// Map Anthropic thinking -> Gemini thinkingBudget/include_thoughts when type==enabled
	if t := gjson.GetBytes(rawJSON, "thinking"); enableThoughtTranslate && t.Exists() && t.IsObject() {
		switch t.Get("type").String() {
		case "enabled":
			if b := t.Get("budget_tokens"); b.Exists() && b.Type == gjson.Number {
				budget := int(b.Int())
				out, _ = sjson.Set(out, "request.generationConfig.thinkingConfig.thinkingBudget", budget)
				out, _ = sjson.Set(out, "request.generationConfig.thinkingConfig.includeThoughts", true)
			}
		case "adaptive", "auto":
			// For adaptive thinking:
			// - If output_config.effort is explicitly present, pass through as thinkingLevel.
			// - Otherwise, treat it as "enabled with target-model maximum" and emit high.
			// ApplyThinking handles clamping to target model's supported levels.
			effort := ""
			if v := gjson.GetBytes(rawJSON, "output_config.effort"); v.Exists() && v.Type == gjson.String {
				effort = strings.ToLower(strings.TrimSpace(v.String()))
			}
			if effort != "" {
				if effort == "max" {
					effort = "high"
				}
				out, _ = sjson.Set(out, "request.generationConfig.thinkingConfig.thinkingLevel", effort)
			} else {
				out, _ = sjson.Set(out, "request.generationConfig.thinkingConfig.thinkingLevel", "high")
			}
			out, _ = sjson.Set(out, "request.generationConfig.thinkingConfig.includeThoughts", true)
		}
	}
	if v := gjson.GetBytes(rawJSON, "temperature"); v.Exists() && v.Type == gjson.Number {
		out, _ = sjson.Set(out, "request.generationConfig.temperature", v.Num)
	}
	if v := gjson.GetBytes(rawJSON, "top_p"); v.Exists() && v.Type == gjson.Number {
		out, _ = sjson.Set(out, "request.generationConfig.topP", v.Num)
	}
	if v := gjson.GetBytes(rawJSON, "top_k"); v.Exists() && v.Type == gjson.Number {
		out, _ = sjson.Set(out, "request.generationConfig.topK", v.Num)
	}
	if v := gjson.GetBytes(rawJSON, "max_tokens"); v.Exists() && v.Type == gjson.Number {
		out, _ = sjson.Set(out, "request.generationConfig.maxOutputTokens", v.Num)
	}

	outBytes := []byte(out)
	outBytes = common.AttachDefaultSafetySettings(outBytes, "request.safetySettings")

	return outBytes
}

// anthropicTextEditorDecl builds a Gemini functionDeclaration for Anthropic's text_editor tool.
func anthropicTextEditorDecl(name string) string {
	schema := util.CleanJSONSchemaForAntigravity(`{"type":"object","properties":{"command":{"type":"string","description":"The command to run","enum":["view","create","str_replace","insert"]},"path":{"type":"string","description":"Absolute path to file"},"file_text":{"type":"string","description":"(create) Content for the new file"},"old_str":{"type":"string","description":"(str_replace) Exact string to replace"},"new_str":{"type":"string","description":"(str_replace/insert) New string to insert"},"insert_line":{"type":"integer","description":"(insert) Line number to insert after"},"view_range":{"type":"array","items":{"type":"integer"},"description":"(view) Optional [start_line, end_line] range"}},"required":["command","path"]}`)
	return `{"name":"` + name + `","description":"View, create, and edit files. Commands: view (read file), create (create new file), str_replace (replace exact string in file), insert (insert text after a line number).","parametersJsonSchema":` + schema + `}`
}

// anthropicBashDecl builds a Gemini functionDeclaration for Anthropic's bash tool.
func anthropicBashDecl(name string) string {
	schema := util.CleanJSONSchemaForAntigravity(`{"type":"object","properties":{"command":{"type":"string","description":"The bash command to execute"},"restart":{"type":"boolean","description":"Set to true to restart the bash session"}},"required":["command"]}`)
	return `{"name":"` + name + `","description":"Execute a bash command in a persistent shell session.","parametersJsonSchema":` + schema + `}`
}

// anthropicComputerDecl builds a Gemini functionDeclaration for Anthropic's computer use tool.
func anthropicComputerDecl(name string) string {
	schema := util.CleanJSONSchemaForAntigravity(`{"type":"object","properties":{"action":{"type":"string","description":"The action to perform","enum":["screenshot","click","double_click","triple_click","type","key","scroll_up","scroll_down","move","drag","wait"]},"coordinate":{"type":"array","items":{"type":"integer"},"description":"[x, y] pixel coordinates for mouse actions"},"text":{"type":"string","description":"Text to type or key combination to press"},"duration":{"type":"integer","description":"Duration in milliseconds for wait action"},"scroll_amount":{"type":"integer","description":"Number of clicks to scroll"}},"required":["action"]}`)
	return `{"name":"` + name + `","description":"Interact with a computer desktop environment (screenshot, click, type, key, scroll, etc.).","parametersJsonSchema":` + schema + `}`
}

// anthropicMemoryDecl builds a Gemini functionDeclaration for Anthropic's memory tool.
func anthropicMemoryDecl(name string) string {
	schema := util.CleanJSONSchemaForAntigravity(`{"type":"object","properties":{"command":{"type":"string","description":"The memory command to execute","enum":["view","create","str_replace","insert","delete","rename"]},"path":{"type":"string","description":"Path to the memory file or directory (must be under /memories)"},"file_text":{"type":"string","description":"(create) Content for the new file"},"old_str":{"type":"string","description":"(str_replace) Exact string to replace"},"new_str":{"type":"string","description":"(str_replace) Replacement string"},"insert_line":{"type":"integer","description":"(insert) Line number to insert after"},"insert_text":{"type":"string","description":"(insert) Text to insert"},"view_range":{"type":"array","items":{"type":"integer"},"description":"(view) Optional [start_line, end_line] range"},"old_path":{"type":"string","description":"(rename) Source path"},"new_path":{"type":"string","description":"(rename) Destination path"}},"required":["command"]}`)
	return `{"name":"` + name + `","description":"Manage persistent memory files across conversations. Commands: view (list directory or read file), create (create new file), str_replace (replace text in file), insert (insert text at line), delete (delete file or directory), rename (move/rename file or directory).","parametersJsonSchema":` + schema + `}`
}

// extractWebFetchContent retrieves the text data from a web_fetch_result object,
// handling both the new nested document format (content.source.data) and the
// legacy flat string format (content as plain string).
func extractWebFetchContent(result gjson.Result) string {
	inner := result.Get("content")
	if inner.IsObject() {
		if data := inner.Get("source.data").String(); data != "" {
			return data
		}
		return inner.Get("data").String()
	}
	return inner.String()
}

func anthropicServerToolNode(toolResult gjson.Result, wrapperKey string) string {
	config := toolResult.Raw
	for _, key := range []string{"type", "name", "cache_control"} {
		config, _ = sjson.Delete(config, key)
	}
	if !gjson.Valid(config) || !gjson.Parse(config).IsObject() {
		config = `{}`
	}
	node := `{}`
	node, _ = sjson.SetRaw(node, wrapperKey, config)
	return node
}
