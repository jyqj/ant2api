package executor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	responsecache "github.com/router-for-me/antigravity2api/internal/cache"
	"github.com/router-for-me/antigravity2api/internal/config"
	"github.com/router-for-me/antigravity2api/internal/registry"
	cliproxyauth "github.com/router-for-me/antigravity2api/sdk/cliproxy/auth"
	log "github.com/sirupsen/logrus"
	"github.com/tidwall/gjson"
)

type antigravityModelsResponseMetadata struct {
	DefaultAgentModelID     string                     `json:"defaultAgentModelId,omitempty"`
	CommandModelIDs         []string                   `json:"commandModelIds,omitempty"`
	TabModelIDs             []string                   `json:"tabModelIds,omitempty"`
	ImageGenerationModelIDs []string                   `json:"imageGenerationModelIds,omitempty"`
	MqueryModelIDs          []string                   `json:"mqueryModelIds,omitempty"`
	WebSearchModelIDs       []string                   `json:"webSearchModelIds,omitempty"`
	CommitMessageModelIDs   []string                   `json:"commitMessageModelIds,omitempty"`
	DeprecatedModelIDs      map[string]map[string]any  `json:"deprecatedModelIds,omitempty"`
	AgentModelSorts         []map[string]any           `json:"agentModelSorts,omitempty"`
}

var (
	antigravityPrimaryModelsCache struct {
		mu       sync.RWMutex
		models   []*registry.ModelInfo
		metadata *antigravityModelsResponseMetadata
	}
	modelsResponseCache = responsecache.NewResponseCache("models", responsecache.DefaultResponseCacheTTL)
)

func cloneAntigravityModels(models []*registry.ModelInfo) []*registry.ModelInfo {
	if len(models) == 0 {
		return nil
	}
	out := make([]*registry.ModelInfo, 0, len(models))
	for _, model := range models {
		if model == nil || strings.TrimSpace(model.ID) == "" {
			continue
		}
		out = append(out, cloneAntigravityModelInfo(model))
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func cloneAntigravityModelInfo(model *registry.ModelInfo) *registry.ModelInfo {
	if model == nil {
		return nil
	}
	clone := *model
	if len(model.SupportedGenerationMethods) > 0 {
		clone.SupportedGenerationMethods = append([]string(nil), model.SupportedGenerationMethods...)
	}
	if len(model.SupportedParameters) > 0 {
		clone.SupportedParameters = append([]string(nil), model.SupportedParameters...)
	}
	if model.Thinking != nil {
		thinkingClone := *model.Thinking
		if len(model.Thinking.Levels) > 0 {
			thinkingClone.Levels = append([]string(nil), model.Thinking.Levels...)
		}
		clone.Thinking = &thinkingClone
	}
	if len(model.QuotaInfo) > 0 {
		clone.QuotaInfo = make(map[string]any, len(model.QuotaInfo))
		for key, value := range model.QuotaInfo {
			clone.QuotaInfo[key] = value
		}
	}
	return &clone
}

func storeAntigravityPrimaryModels(models []*registry.ModelInfo) bool {
	return storeAntigravityPrimaryModelsWithMetadata(models, nil)
}

func storeAntigravityPrimaryModelsWithMetadata(models []*registry.ModelInfo, meta *antigravityModelsResponseMetadata) bool {
	cloned := cloneAntigravityModels(models)
	if len(cloned) == 0 {
		return false
	}
	antigravityPrimaryModelsCache.mu.Lock()
	antigravityPrimaryModelsCache.models = cloned
	if meta != nil {
		antigravityPrimaryModelsCache.metadata = meta
	}
	antigravityPrimaryModelsCache.mu.Unlock()
	return true
}

func loadAntigravityPrimaryModels() []*registry.ModelInfo {
	antigravityPrimaryModelsCache.mu.RLock()
	cloned := cloneAntigravityModels(antigravityPrimaryModelsCache.models)
	antigravityPrimaryModelsCache.mu.RUnlock()
	return cloned
}

func fallbackAntigravityPrimaryModels() []*registry.ModelInfo {
	models := loadAntigravityPrimaryModels()
	if len(models) > 0 {
		log.Debugf("antigravity executor: using cached primary model list (%d models)", len(models))
	}
	return models
}

func FetchAntigravityModels(ctx context.Context, auth *cliproxyauth.Auth, cfg *config.Config) []*registry.ModelInfo {
	if auth == nil {
		return fallbackAntigravityPrimaryModels()
	}
	token := metaStringValue(auth.Metadata, "access_token")
	if strings.TrimSpace(token) == "" {
		return fallbackAntigravityPrimaryModels()
	}

	cacheKey := antigravityAuthType
	if auth != nil && auth.ID != "" {
		cacheKey = auth.ID
	}

	rawResp, err := modelsResponseCache.GetOrFetch(cacheKey, func() ([]byte, error) {
		return fetchAntigravityModelsUpstream(ctx, auth, cfg, token)
	})
	if err != nil || len(rawResp) == 0 {
		return fallbackAntigravityPrimaryModels()
	}

	models, meta := parseAntigravityModelsResponse(rawResp)
	if len(models) == 0 {
		log.Debug("antigravity executor: parsed empty model list from cached/fetched response")
		return fallbackAntigravityPrimaryModels()
	}
	storeAntigravityPrimaryModelsWithMetadata(models, meta)
	if auth != nil {
		if auth.Metadata == nil {
			auth.Metadata = make(map[string]any)
		}
		if meta != nil {
			auth.Metadata["models_metadata"] = meta
		}
	}
	return models
}

func fetchAntigravityModelsUpstream(ctx context.Context, auth *cliproxyauth.Auth, cfg *config.Config, token string) ([]byte, error) {
	baseURLs := antigravityBaseURLFallbackOrder(auth)
	httpClient := newAntigravityHTTPClient(ctx, cfg, auth, 0)
	projectID := resolveProjectID(auth)

	var lastErr error
	for idx, baseURL := range baseURLs {
		modelsURL := baseURL + antigravityModelsPath

		payload := []byte(`{}`)
		if projectID != "" {
			payload = []byte(fmt.Sprintf(`{"project": "%s"}`, projectID))
		}
		httpReq, errReq := newAntigravityRequest(
			ctx,
			http.MethodPost,
			modelsURL,
			payload,
			token,
			resolveUserAgent(auth),
			projectID,
			resolveHost(baseURL),
			nil,
		)
		if errReq != nil {
			return nil, errReq
		}

		statusCode, bodyBytes, errDo := executeAntigravityRequest(ctx, cfg, httpClient, httpReq, payload)
		if errDo != nil {
			if errors.Is(errDo, context.Canceled) || errors.Is(errDo, context.DeadlineExceeded) {
				return nil, errDo
			}
			lastErr = errDo
			if idx+1 < len(baseURLs) {
				log.Debugf("antigravity executor: models request error on base url %s, retrying with fallback: %s", baseURL, baseURLs[idx+1])
				continue
			}
			return nil, lastErr
		}

		if statusCode != http.StatusOK {
			lastErr = fmt.Errorf("models fetch status %d", statusCode)
			if idx+1 < len(baseURLs) {
				log.Debugf("antigravity executor: models request failed (status %d) on %s, retrying with fallback: %s", statusCode, baseURL, baseURLs[idx+1])
				continue
			}
			return nil, lastErr
		}

		if !gjson.GetBytes(bodyBytes, "models").Exists() {
			lastErr = fmt.Errorf("models field missing in response")
			if idx+1 < len(baseURLs) {
				log.Debugf("antigravity executor: models field missing on %s, retrying with fallback: %s", baseURL, baseURLs[idx+1])
				continue
			}
			return nil, lastErr
		}

		return bodyBytes, nil
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, fmt.Errorf("all base urls exhausted for models fetch")
}

func parseAntigravityModelsResponse(bodyBytes []byte) ([]*registry.ModelInfo, *antigravityModelsResponseMetadata) {
	result := gjson.GetBytes(bodyBytes, "models")
	if !result.Exists() {
		return nil, nil
	}

	type modelEntry struct {
		id   string
		data gjson.Result
	}

	var entries []modelEntry
	if result.IsArray() {
		for _, item := range result.Array() {
			id := strings.TrimSpace(item.Get("name").String())
			if id != "" {
				entries = append(entries, modelEntry{id: id, data: item})
			}
		}
	} else if result.IsObject() {
		result.ForEach(func(key, value gjson.Result) bool {
			id := strings.TrimSpace(key.String())
			if id != "" && value.IsObject() {
				entries = append(entries, modelEntry{id: id, data: value})
			}
			return true
		})
	}

	modelConfig := registry.GetAntigravityModelConfig()
	models := make([]*registry.ModelInfo, 0, len(entries))
	now := time.Now().Unix()

	for _, entry := range entries {
		modelID := entry.id
		modelData := entry.data

		displayName := strings.TrimSpace(modelData.Get("displayName").String())
		if displayName == "" {
			displayName = modelID
		}

		modelCfg := modelConfig[modelID]
		modelInfo := &registry.ModelInfo{
			ID:          modelID,
			Name:        modelID,
			Description: displayName,
			DisplayName: displayName,
			Version:     modelID,
			Object:      "model",
			Created:     now,
			OwnedBy:     antigravityAuthType,
			Type:        antigravityAuthType,
		}
		modelInfo.APIProvider = strings.TrimSpace(modelData.Get("apiProvider").String())
		modelInfo.ModelProvider = strings.TrimSpace(modelData.Get("modelProvider").String())
		modelInfo.TokenizerType = strings.TrimSpace(modelData.Get("tokenizerType").String())
		modelInfo.ToolFormatterType = strings.TrimSpace(modelData.Get("toolFormatterType").String())
		modelInfo.SupportsThinking = modelData.Get("supportsThinking").Bool()
		modelInfo.SupportsCumulativeContext = modelData.Get("supportsCumulativeContext").Bool()
		modelInfo.SupportsEstimateTokenCounter = modelData.Get("supportsEstimateTokenCounter").Bool()
		modelInfo.AddCursorToFindReplaceTarget = modelData.Get("addCursorToFindReplaceTarget").Bool()
		modelInfo.TabJumpPrintLineRange = modelData.Get("tabJumpPrintLineRange").Bool()
		modelInfo.RequiresLeadInGeneration = modelData.Get("requiresLeadInGeneration").Bool()
		modelInfo.Recommended = modelData.Get("recommended").Bool()

		inputModalities := []string{"TEXT"}
		if modelData.Get("supportsImages").Bool() {
			inputModalities = append(inputModalities, "IMAGE")
		}
		if modelData.Get("supportsVideo").Bool() {
			inputModalities = append(inputModalities, "VIDEO")
		}
		modelInfo.SupportedInputModalities = inputModalities
		modelInfo.SupportedOutputModalities = []string{"TEXT"}

		if maxTok := modelData.Get("maxTokens").Int(); maxTok > 0 {
			modelInfo.InputTokenLimit = int(maxTok)
		}
		if maxOut := modelData.Get("maxOutputTokens").Int(); maxOut > 0 {
			modelInfo.OutputTokenLimit = int(maxOut)
		}
		if quotaNode := modelData.Get("quotaInfo"); quotaNode.Exists() && quotaNode.IsObject() {
			var quotaInfo map[string]any
			if err := json.Unmarshal([]byte(quotaNode.Raw), &quotaInfo); err == nil && len(quotaInfo) > 0 {
				modelInfo.QuotaInfo = quotaInfo
			}
		}

		modelInfo.SupportedGenerationMethods = []string{"generateContent", "countTokens"}

		var thinking *registry.ThinkingSupport
		if modelCfg != nil && modelCfg.Thinking != nil {
			clone := *modelCfg.Thinking
			if len(modelCfg.Thinking.Levels) > 0 {
				clone.Levels = append([]string(nil), modelCfg.Thinking.Levels...)
			}
			thinking = &clone
		}
		if modelInfo.SupportsThinking {
			if thinking == nil {
				thinking = &registry.ThinkingSupport{}
			}
			thinking.ZeroAllowed = true
			if minBudget := int(modelData.Get("minThinkingBudget").Int()); minBudget > 0 {
				thinking.Min = minBudget
			}
			if budget := int(modelData.Get("thinkingBudget").Int()); budget > 0 {
				thinking.Max = budget
			} else if budget == -1 {
				thinking.DynamicAllowed = true
			}
		}

		if modelCfg != nil {
			if modelCfg.MaxCompletionTokens > 0 {
				modelInfo.MaxCompletionTokens = modelCfg.MaxCompletionTokens
			}
		}
		modelInfo.Thinking = thinking
		models = append(models, modelInfo)
	}

	meta := parseAntigravityModelsMetadata(bodyBytes)
	return models, meta
}

func parseAntigravityModelsMetadata(bodyBytes []byte) *antigravityModelsResponseMetadata {
	root := gjson.ParseBytes(bodyBytes)
	meta := &antigravityModelsResponseMetadata{}
	hasAny := false

	if v := root.Get("defaultAgentModelId"); v.Exists() {
		meta.DefaultAgentModelID = strings.TrimSpace(v.String())
		hasAny = true
	}
	for _, pair := range []struct {
		key  string
		dest *[]string
	}{
		{"commandModelIds", &meta.CommandModelIDs},
		{"tabModelIds", &meta.TabModelIDs},
		{"imageGenerationModelIds", &meta.ImageGenerationModelIDs},
		{"mqueryModelIds", &meta.MqueryModelIDs},
		{"webSearchModelIds", &meta.WebSearchModelIDs},
		{"commitMessageModelIds", &meta.CommitMessageModelIDs},
	} {
		if arr := root.Get(pair.key); arr.IsArray() {
			for _, item := range arr.Array() {
				if id := strings.TrimSpace(item.String()); id != "" {
					*pair.dest = append(*pair.dest, id)
				}
			}
			hasAny = true
		}
	}
	if deprecated := root.Get("deprecatedModelIds"); deprecated.Exists() && deprecated.IsObject() {
		meta.DeprecatedModelIDs = make(map[string]map[string]any)
		deprecated.ForEach(func(key, value gjson.Result) bool {
			if !value.IsObject() {
				return true
			}
			entry := make(map[string]any)
			if err := json.Unmarshal([]byte(value.Raw), &entry); err == nil {
				meta.DeprecatedModelIDs[strings.TrimSpace(key.String())] = entry
			}
			return true
		})
		hasAny = true
	}
	if sorts := root.Get("agentModelSorts"); sorts.IsArray() {
		for _, sortEntry := range sorts.Array() {
			if !sortEntry.IsObject() {
				continue
			}
			entry := make(map[string]any)
			if err := json.Unmarshal([]byte(sortEntry.Raw), &entry); err == nil && len(entry) > 0 {
				meta.AgentModelSorts = append(meta.AgentModelSorts, entry)
			}
		}
		if len(meta.AgentModelSorts) > 0 {
			hasAny = true
		}
	}

	if !hasAny {
		return nil
	}
	return meta
}
