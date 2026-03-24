package executor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	agauth "github.com/router-for-me/antigravity2api/internal/auth/antigravity"
	responsecache "github.com/router-for-me/antigravity2api/internal/cache"
	"github.com/router-for-me/antigravity2api/internal/config"
	cliproxyauth "github.com/router-for-me/antigravity2api/sdk/cliproxy/auth"
	cliproxyexecutor "github.com/router-for-me/antigravity2api/sdk/cliproxy/executor"
	log "github.com/sirupsen/logrus"
	"github.com/tidwall/gjson"
)

const (
	antigravityLoadCodeAssistPath          = "/v1internal:loadCodeAssist"
	antigravityUserInfoPath                = "/v1internal:fetchUserInfo"
	antigravityAdminControlsPath           = "/v1internal:fetchAdminControls"
	antigravityRecordCodeAssistMetricsPath = "/v1internal:recordCodeAssistMetrics"
	antigravityRequestTypeMetadataKey      = "antigravity_request_type"

	antigravityPeopleInfoEndpoint       = "https://www.googleapis.com/oauth2/v2/userinfo"
	antigravityUnleashBaseURL           = "https://antigravity-unleash.goog/api"
	antigravityUnleashRegisterPath      = "/client/register"
	antigravityUnleashFeaturesPath      = "/client/features"
	antigravityUnleashMetricsPath       = "/client/metrics"
	antigravityUnleashAPIKey            = "*:production.e44558998bfc35ea9584dc65858e4485fdaa5d7ef46903e0c67712d1"
	antigravityUnleashAppName           = "codeium-language-server"
	antigravityUnleashSpecVersion       = "4.3.1"
	antigravityUnleashSDKVersion        = "unleash-client-go:4.5.0"
	antigravityUnleashUserAgent         = "codeium-language-server"
	antigravityUnleashRefreshInterval   = 60 * time.Second
	antigravityInitializationStateKey   = "antigravity_initialization_state_id"
	antigravityCascadeIDMapKey          = "antigravity_cascade_id_map"
	antigravityTrajectoryLastInvokedKey = "antigravity_trajectory_last_invoked_at"
)

var (
	peopleInfoResponseCache       = responsecache.NewResponseCache("people_info", responsecache.DefaultResponseCacheTTL)
	userInfoResponseCache         = responsecache.NewResponseCache("user_info", responsecache.DefaultResponseCacheTTL)
	loadCodeAssistResponseCache   = responsecache.NewResponseCache("load_code_assist", responsecache.DefaultResponseCacheTTL)
	adminControlsResponseCache    = responsecache.NewResponseCache("admin_controls", responsecache.DefaultResponseCacheTTL)
	unleashContextResponseCache   = responsecache.NewResponseCache("unleash_context", antigravityUnleashRefreshInterval)
	unleashFeaturesResponseCache  = responsecache.NewResponseCache("unleash_features", antigravityUnleashRefreshInterval)
	unleashRegisterResponseCache  = responsecache.NewResponseCache("unleash_register", time.Hour)
	antigravityControlPlaneEvents sync.Map
	antigravityTrajectoryStates   sync.Map
)

type antigravityStartupSnapshot struct {
	ProjectID        string
	UserTierID       string
	CurrentTierID    string
	CurrentTierName  string
	PaidTierID       string
	PaidTierName     string
	RegionCode       string
	DisableTelemetry bool
	DisableUnleash   bool
	LoadCodeAssist   map[string]any
	UserInfo         map[string]any
	PeopleInfo       map[string]any
	AdminControls    map[string]any
	PlanInfo         map[string]any
	UnleashContext   map[string]any
}

type antigravityTrajectoryExportState struct {
	mu                sync.Mutex
	NextStepIndex     int
	NextMetadataIndex int
	ExecutorMetadatas []map[string]any
}

func ensureAntigravityDeviceFingerprint(auth *cliproxyauth.Auth) string {
	if auth == nil {
		return ""
	}
	if auth.Metadata == nil {
		auth.Metadata = make(map[string]any)
	}
	if fp, ok := auth.Metadata["device_fingerprint"].(string); ok && strings.TrimSpace(fp) != "" {
		return strings.TrimSpace(fp)
	}
	fp := uuid.NewString()
	auth.Metadata["device_fingerprint"] = fp
	return fp
}

func ensureAntigravitySessionID(auth *cliproxyauth.Auth) string {
	if auth == nil {
		return generateSessionID()
	}
	if auth.Metadata == nil {
		auth.Metadata = make(map[string]any)
	}
	if sessionID, ok := auth.Metadata["antigravity_session_id"].(string); ok && strings.TrimSpace(sessionID) != "" {
		return strings.TrimSpace(sessionID)
	}
	seed := ensureAntigravityDeviceFingerprint(auth)
	h := fnv.New64a()
	_, _ = h.Write([]byte(seed))
	sessionID := strconv.FormatUint(h.Sum64(), 10)
	auth.Metadata["antigravity_session_id"] = sessionID
	return sessionID
}

func resolveAntigravityTelemetryMode(auth *cliproxyauth.Auth) string {
	if antigravityMainChainOnly(auth) {
		return "none"
	}
	if auth == nil || auth.Metadata == nil {
		return "minimal"
	}
	if mode, ok := auth.Metadata["telemetry_mode"].(string); ok {
		switch strings.ToLower(strings.TrimSpace(mode)) {
		case "none", "off", "disabled":
			return "none"
		case "minimal", "min":
			return "minimal"
		}
	}
	return "minimal"
}

func antigravityMainChainOnly(auth *cliproxyauth.Auth) bool {
	if auth == nil || auth.Metadata == nil {
		return true
	}
	for _, key := range []string{"main_chain_only", "mainChainOnly"} {
		switch raw := auth.Metadata[key].(type) {
		case bool:
			return raw
		case string:
			switch strings.ToLower(strings.TrimSpace(raw)) {
			case "1", "true", "yes", "on", "enabled":
				return true
			case "0", "false", "no", "off", "disabled":
				return false
			}
		}
	}
	return true
}

func antigravityCacheKey(auth *cliproxyauth.Auth) string {
	if auth == nil {
		return "default"
	}
	if auth.ID != "" {
		return auth.ID
	}
	if email, ok := auth.Metadata["email"].(string); ok && strings.TrimSpace(email) != "" {
		return strings.TrimSpace(email)
	}
	return "default"
}

func clearAntigravityResponseCaches() {
	modelsResponseCache.ClearAndRefresh()
	peopleInfoResponseCache.ClearAndRefresh()
	userInfoResponseCache.ClearAndRefresh()
	loadCodeAssistResponseCache.ClearAndRefresh()
	adminControlsResponseCache.ClearAndRefresh()
	unleashContextResponseCache.ClearAndRefresh()
	unleashFeaturesResponseCache.ClearAndRefresh()
	unleashRegisterResponseCache.ClearAndRefresh()
	clearAntigravityTransientState()
}

func clearAntigravityTransientState() {
	antigravityControlPlaneEvents.Range(func(key, _ any) bool {
		antigravityControlPlaneEvents.Delete(key)
		return true
	})
	antigravityTrajectoryStates.Range(func(key, _ any) bool {
		antigravityTrajectoryStates.Delete(key)
		return true
	})
	clearAntigravityCascadeStateMachine()
}

func warmAntigravityControlPlane(ctx context.Context, auth *cliproxyauth.Auth, cfg *config.Config, token string) *antigravityStartupSnapshot {
	if auth == nil || strings.TrimSpace(token) == "" {
		return nil
	}
	ensureAntigravityDeviceFingerprint(auth)
	ensureAntigravitySessionID(auth)

	cacheKey := antigravityCacheKey(auth)
	projectID := resolveProjectID(auth)
	httpClient := newAntigravityHTTPClient(ctx, cfg, auth, 0)
	snapshot := &antigravityStartupSnapshot{ProjectID: projectID}
	mainChainOnly := antigravityMainChainOnly(auth)

	if rawLoad, err := loadCodeAssistResponseCache.GetOrFetch(cacheKey, func() ([]byte, error) {
		return fetchAntigravityStartupPOST(ctx, httpClient, auth, token, cfg, antigravityLoadCodeAssistPath, map[string]any{
			"metadata": map[string]any{"ideType": agauth.StartupIdeType},
		})
	}); err == nil && len(rawLoad) > 0 {
		if cfg != nil && cfg.Debug {
			preview := string(rawLoad)
			if len(preview) > 1500 {
				preview = preview[:1500] + "...(truncated)"
			}
			log.Debugf("antigravity control plane: loadCodeAssist response: %s", preview)
		}
		storeAuthJSON(auth, "load_code_assist", rawLoad)
		if state := parseLoadCodeAssistSnapshot(rawLoad); state != nil {
			snapshot = mergeAntigravitySnapshot(snapshot, state)
			projectID = snapshot.ProjectID
			if auth.Metadata == nil {
				auth.Metadata = make(map[string]any)
			}
			if projectID != "" {
				auth.Metadata["project_id"] = projectID
			}
			if snapshot.UserTierID != "" {
				auth.Metadata["user_tier_id"] = snapshot.UserTierID
			}
		}
	} else if err != nil {
		log.Debugf("antigravity control plane: loadCodeAssist warmup failed: %v", err)
	}

	if !mainChainOnly {
		if rawPeople, err := peopleInfoResponseCache.GetOrFetch(cacheKey, func() ([]byte, error) {
			return fetchAntigravityPeopleInfo(ctx, httpClient, auth, token, cfg)
		}); err == nil && len(rawPeople) > 0 {
			snapshot.PeopleInfo = jsonObject(rawPeople)
			storeAuthJSON(auth, "people_info", rawPeople)
		} else if err != nil {
			log.Debugf("antigravity control plane: fetchPeopleInfo warmup failed: %v", err)
		}
	}

	if projectID == "" {
		projectID = tryOnboardUser(ctx, httpClient, auth, token, cfg, snapshot)
		if projectID != "" {
			snapshot.ProjectID = projectID
			if auth.Metadata == nil {
				auth.Metadata = make(map[string]any)
			}
			auth.Metadata["project_id"] = projectID
			loadCodeAssistResponseCache.Delete(cacheKey)
		}
	}

	if projectID == "" {
		snapshot.PlanInfo = buildAntigravityPlanInfo(snapshot)
		if auth.Metadata == nil {
			auth.Metadata = make(map[string]any)
		}
		auth.Metadata["plan_info"] = cloneJSONMap(snapshot.PlanInfo)
		auth.Metadata["user_status"] = buildAntigravityUserStatus(snapshot)
		return snapshot
	}

	userInfoKey := cacheKey + ":" + projectID
	if rawUserInfo, err := userInfoResponseCache.GetOrFetch(userInfoKey, func() ([]byte, error) {
		return fetchAntigravityStartupPOST(ctx, httpClient, auth, token, cfg, antigravityUserInfoPath, map[string]any{})
	}); err == nil && len(rawUserInfo) > 0 {
		snapshot.UserInfo = jsonObject(rawUserInfo)
		storeAuthJSON(auth, "fetch_user_info", rawUserInfo)
		userInfoRoot := gjson.ParseBytes(rawUserInfo)
		if region := strings.TrimSpace(userInfoRoot.Get("regionCode").String()); region != "" {
			snapshot.RegionCode = region
		}
		if telemetryEnabled := userInfoRoot.Get("userSettings.telemetryEnabled"); telemetryEnabled.Exists() && !telemetryEnabled.Bool() {
			snapshot.DisableTelemetry = true
		}
		if auth.Metadata == nil {
			auth.Metadata = make(map[string]any)
		}
		if snapshot.RegionCode != "" {
			auth.Metadata["region_code"] = snapshot.RegionCode
		}
	} else if err != nil {
		log.Debugf("antigravity control plane: fetchUserInfo warmup failed: %v", err)
	}

	if rawAdmin, err := adminControlsResponseCache.GetOrFetch(userInfoKey, func() ([]byte, error) {
		return fetchAntigravityAdminControls(ctx, httpClient, auth, token, cfg, projectID)
	}); err == nil && len(rawAdmin) > 0 {
		snapshot.AdminControls = jsonObject(rawAdmin)
		storeAuthJSON(auth, "admin_controls", rawAdmin)
		if gjson.GetBytes(rawAdmin, "disableTelemetry").Bool() || gjson.GetBytes(rawAdmin, "disable_telemetry").Bool() {
			snapshot.DisableTelemetry = true
		}
		if gjson.GetBytes(rawAdmin, "disableUnleash").Bool() || gjson.GetBytes(rawAdmin, "disable_unleash").Bool() {
			snapshot.DisableUnleash = true
		}
	} else if err != nil {
		log.Debugf("antigravity control plane: fetchAdminControls warmup failed: %v", err)
	}

	if auth.Metadata == nil {
		auth.Metadata = make(map[string]any)
	}
	auth.Metadata["disable_telemetry"] = snapshot.DisableTelemetry

	if !mainChainOnly {
		if !fetchAntigravityUnleashContextFields(ctx, httpClient, auth, token, cfg, projectID) {
			snapshot.DisableUnleash = true
		}

		if rawContext, err := unleashContextResponseCache.GetOrFetch(userInfoKey, func() ([]byte, error) {
			return buildAntigravityUnleashContext(snapshot, auth, token), nil
		}); err == nil && len(rawContext) > 0 {
			snapshot.UnleashContext = jsonObject(rawContext)
			storeAuthJSON(auth, "unleash_context", rawContext)
		}

		if !snapshot.DisableUnleash {
			if rawFeatures, err := syncAntigravityUnleash(ctx, httpClient, auth, token, cfg, snapshot); err == nil && len(rawFeatures) > 0 {
				storeAuthJSON(auth, "unleash_features", rawFeatures)
			} else if err != nil {
				log.Debugf("antigravity control plane: unleash sync failed: %v", err)
			}
		}
	}

	snapshot.PlanInfo = buildAntigravityPlanInfo(snapshot)
	auth.Metadata["plan_info"] = cloneJSONMap(snapshot.PlanInfo)
	auth.Metadata["user_status"] = buildAntigravityUserStatus(snapshot)
	if snapshot.RegionCode != "" {
		auth.Metadata["region_code"] = snapshot.RegionCode
	}

	return snapshot
}

func mergeAntigravitySnapshot(base, update *antigravityStartupSnapshot) *antigravityStartupSnapshot {
	if base == nil {
		base = &antigravityStartupSnapshot{}
	}
	if update == nil {
		return base
	}
	merged := *base
	if update.ProjectID != "" {
		merged.ProjectID = update.ProjectID
	}
	if update.UserTierID != "" {
		merged.UserTierID = update.UserTierID
	}
	if update.CurrentTierID != "" {
		merged.CurrentTierID = update.CurrentTierID
	}
	if update.CurrentTierName != "" {
		merged.CurrentTierName = update.CurrentTierName
	}
	if update.PaidTierID != "" {
		merged.PaidTierID = update.PaidTierID
	}
	if update.PaidTierName != "" {
		merged.PaidTierName = update.PaidTierName
	}
	if update.RegionCode != "" {
		merged.RegionCode = update.RegionCode
	}
	if len(update.LoadCodeAssist) > 0 {
		merged.LoadCodeAssist = cloneJSONMap(update.LoadCodeAssist)
	}
	if len(update.UserInfo) > 0 {
		merged.UserInfo = cloneJSONMap(update.UserInfo)
	}
	if len(update.PeopleInfo) > 0 {
		merged.PeopleInfo = cloneJSONMap(update.PeopleInfo)
	}
	if len(update.AdminControls) > 0 {
		merged.AdminControls = cloneJSONMap(update.AdminControls)
	}
	merged.DisableTelemetry = base.DisableTelemetry || update.DisableTelemetry
	merged.DisableUnleash = base.DisableUnleash || update.DisableUnleash
	return &merged
}

func buildAntigravityPlanInfo(snapshot *antigravityStartupSnapshot) map[string]any {
	tierID := strings.ToLower(strings.TrimSpace(firstNonEmpty(snapshot.UserTierID, snapshot.CurrentTierID, snapshot.PaidTierID)))
	planName := strings.TrimSpace(firstNonEmpty(snapshot.CurrentTierName, snapshot.PaidTierName, snapshot.UserTierID, snapshot.PaidTierID, "Antigravity"))

	planInfo := map[string]any{
		"teamsTier":                          "",
		"planName":                           planName,
		"hasAutocompleteFastMode":            true,
		"allowStickyPremiumModels":           false,
		"hasForgeAccess":                     false,
		"disableCodeSnippetTelemetry":        snapshot.DisableTelemetry,
		"allowPremiumCommandModels":          false,
		"hasTabToJump":                       true,
		"maxNumPremiumChatMessages":          50,
		"maxNumChatInputTokens":              1048576,
		"maxCustomChatInstructionCharacters": 4000,
		"maxNumPinnedContextItems":           20,
		"maxLocalIndexSize":                  int64(2 << 30),
		"maxUnclaimedSites":                  1,
		"monthlyPromptCredits":               500,
		"monthlyFlowCredits":                 50,
		"monthlyFlexCreditPurchaseAmount":    250,
		"isTeams":                            false,
		"isEnterprise":                       false,
		"canBuyMoreCredits":                  true,
	}

	switch {
	case strings.Contains(tierID, "ultra") || strings.Contains(tierID, "enterprise"):
		planInfo["allowStickyPremiumModels"] = true
		planInfo["hasForgeAccess"] = true
		planInfo["allowPremiumCommandModels"] = true
		planInfo["maxNumPremiumChatMessages"] = 2000
		planInfo["maxCustomChatInstructionCharacters"] = 16000
		planInfo["maxNumPinnedContextItems"] = 100
		planInfo["maxLocalIndexSize"] = int64(20 << 30)
		planInfo["maxUnclaimedSites"] = 50
		planInfo["monthlyPromptCredits"] = 10000
		planInfo["monthlyFlowCredits"] = 2000
		planInfo["monthlyFlexCreditPurchaseAmount"] = 0
		planInfo["canBuyMoreCredits"] = false
		planInfo["isEnterprise"] = strings.Contains(tierID, "enterprise")
	case strings.Contains(tierID, "standard") || strings.Contains(tierID, "premium"):
		planInfo["allowStickyPremiumModels"] = true
		planInfo["hasForgeAccess"] = true
		planInfo["allowPremiumCommandModels"] = true
		planInfo["maxNumPremiumChatMessages"] = 500
		planInfo["maxCustomChatInstructionCharacters"] = 8000
		planInfo["maxNumPinnedContextItems"] = 50
		planInfo["maxLocalIndexSize"] = int64(10 << 30)
		planInfo["maxUnclaimedSites"] = 10
		planInfo["monthlyPromptCredits"] = 2500
		planInfo["monthlyFlowCredits"] = 500
		planInfo["monthlyFlexCreditPurchaseAmount"] = 500
	}

	if gcpManaged, ok := snapshot.LoadCodeAssist["gcpManaged"].(bool); ok && gcpManaged {
		planInfo["canBuyMoreCredits"] = false
	}
	if gjson.GetBytes(marshalJSON(snapshot.AdminControls), "disableFeedback").Bool() || gjson.GetBytes(marshalJSON(snapshot.AdminControls), "disable_feedback").Bool() {
		planInfo["allowPremiumCommandModels"] = false
	}
	return planInfo
}

func buildAntigravityUserStatus(snapshot *antigravityStartupSnapshot) map[string]any {
	userSettings := map[string]any{}
	if rawSettings, ok := snapshot.UserInfo["userSettings"].(map[string]any); ok {
		for key, value := range rawSettings {
			userSettings[key] = value
		}
	}
	userSettings["telemetryEnabled"] = !snapshot.DisableTelemetry
	if snapshot.DisableUnleash {
		userSettings["disableUnleash"] = true
	}

	isDisabled := false
	hasUsedAntigravity := snapshot.ProjectID != ""
	userStatus := map[string]any{
		"isEnabled":                       !isDisabled,
		"isDisabled":                      isDisabled,
		"hasUsedAntigravity":              hasUsedAntigravity,
		"disableTelemetry":                snapshot.DisableTelemetry,
		"userDataCollectionForceDisabled": snapshot.DisableTelemetry,
		"cloudaicompanionProject":         snapshot.ProjectID,
		"regionCode":                      snapshot.RegionCode,
		"userTierId":                      snapshot.UserTierID,
		"currentTierId":                   snapshot.CurrentTierID,
		"currentTierName":                 snapshot.CurrentTierName,
		"paidTierId":                      snapshot.PaidTierID,
		"paidTierName":                    snapshot.PaidTierName,
		"userSettings":                    userSettings,
		"userMemories":                    buildAntigravityUserMemories(snapshot.PeopleInfo),
		"planInfo":                        cloneJSONMap(snapshot.PlanInfo),
	}
	if email := strings.TrimSpace(anyToTrimmedString(snapshot.PeopleInfo["email"])); email != "" {
		userStatus["email"] = email
	}
	if name := strings.TrimSpace(anyToTrimmedString(snapshot.PeopleInfo["name"])); name != "" {
		userStatus["name"] = name
	}
	if picture := strings.TrimSpace(anyToTrimmedString(snapshot.PeopleInfo["picture"])); picture != "" {
		userStatus["picture"] = picture
	}
	return map[string]any{
		"userStatus": userStatus,
		"planInfo":   cloneJSONMap(snapshot.PlanInfo),
	}
}

func buildAntigravityUserMemories(peopleInfo map[string]any) []any {
	if len(peopleInfo) == 0 {
		return nil
	}
	memory := map[string]any{}
	if email := strings.TrimSpace(anyToTrimmedString(peopleInfo["email"])); email != "" {
		memory["email"] = email
	}
	if name := strings.TrimSpace(anyToTrimmedString(peopleInfo["name"])); name != "" {
		memory["displayName"] = name
	}
	if picture := strings.TrimSpace(anyToTrimmedString(peopleInfo["picture"])); picture != "" {
		memory["photoUrl"] = picture
	}
	if len(memory) == 0 {
		return nil
	}
	memory["type"] = "profile"
	return []any{memory}
}

func buildAntigravityUnleashContext(snapshot *antigravityStartupSnapshot, auth *cliproxyauth.Auth, token string) []byte {
	payload := map[string]any{
		"userId":    strings.TrimSpace(token),
		"sessionId": ensureAntigravitySessionID(auth),
		"properties": map[string]string{
			"ide":              agauth.StartupIDEName,
			"ideVersion":       agauth.StartupIDEVersionFromMetadata(metadataOrNil(auth)),
			"disableTelemetry": strconv.FormatBool(snapshot.DisableTelemetry),
		},
	}
	if auth != nil && auth.Metadata != nil {
		if ls, ok := auth.Metadata["unleash_load_score"].(int64); ok && ls > 0 {
			payload["loadScore"] = int(ls)
		}
		if country := anyToTrimmedString(auth.Metadata["unleash_country"]); country != "" {
			payload["country"] = country
		}
		if continent := anyToTrimmedString(auth.Metadata["unleash_continent"]); continent != "" {
			payload["continent"] = continent
		}
		if timeZone := anyToTrimmedString(auth.Metadata["unleash_time_zone"]); timeZone != "" {
			payload["timeZone"] = timeZone
		}
	}
	raw, _ := json.Marshal(payload)
	return raw
}

func parseLoadCodeAssistSnapshot(raw []byte) *antigravityStartupSnapshot {
	root := gjson.ParseBytes(raw)
	projectID := strings.TrimSpace(root.Get("cloudaicompanionProject").String())
	currentTierID := strings.TrimSpace(root.Get("currentTier.id").String())
	currentTierName := strings.TrimSpace(root.Get("currentTier.name").String())
	paidTierID := strings.TrimSpace(root.Get("paidTier.id").String())
	paidTierName := strings.TrimSpace(root.Get("paidTier.name").String())
	userTierID := paidTierID
	if userTierID == "" {
		userTierID = currentTierID
	}
	if userTierID == "" {
		root.Get("allowedTiers").ForEach(func(_, value gjson.Result) bool {
			if value.Get("isDefault").Bool() {
				userTierID = strings.TrimSpace(value.Get("id").String())
				if currentTierName == "" {
					currentTierName = strings.TrimSpace(value.Get("name").String())
				}
				return false
			}
			return true
		})
	}
	snapshot := &antigravityStartupSnapshot{
		ProjectID:       projectID,
		UserTierID:      userTierID,
		CurrentTierID:   currentTierID,
		CurrentTierName: currentTierName,
		PaidTierID:      paidTierID,
		PaidTierName:    paidTierName,
		LoadCodeAssist:  jsonObject(raw),
	}
	return snapshot
}

const antigravityOnboardUserPath = "/v1internal:onboardUser"

func tryOnboardUser(ctx context.Context, httpClient *http.Client, auth *cliproxyauth.Auth, token string, cfg *config.Config, snapshot *antigravityStartupSnapshot) string {
	tierID := ""
	if snapshot != nil {
		tierID = strings.TrimSpace(snapshot.UserTierID)
	}
	if tierID == "" {
		tierID = "legacy-tier"
	}
	log.Debugf("antigravity control plane: attempting onboardUser with tier=%s", tierID)

	payload := map[string]any{
		"tierId": tierID,
		"metadata": agauth.StartupRequestMetadataForProfile(
			agauth.StartupIDEVersionFromMetadata(auth.Metadata),
			agauth.StartupPlatformFromMetadata(auth.Metadata),
			true,
		),
	}
	for attempt := 1; attempt <= 3; attempt++ {
		raw, err := fetchAntigravityStartupPOST(ctx, httpClient, auth, token, cfg, antigravityOnboardUserPath, payload)
		if err != nil {
			log.Debugf("antigravity control plane: onboardUser attempt %d failed: %v", attempt, err)
			return ""
		}
		pid := strings.TrimSpace(gjson.GetBytes(raw, "cloudaicompanionProject").String())
		if pid != "" {
			log.Infof("antigravity control plane: onboardUser resolved project=%s", pid)
			return pid
		}
		status := strings.TrimSpace(gjson.GetBytes(raw, "status").String())
		if status == "IN_PROGRESS" || status == "PENDING" {
			log.Debugf("antigravity control plane: onboardUser status=%s, retrying...", status)
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
			continue
		}
		break
	}
	return ""
}

func fetchAntigravityStartupPOST(ctx context.Context, httpClient *http.Client, auth *cliproxyauth.Auth, token string, cfg *config.Config, path string, payload map[string]any) ([]byte, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	base := buildBaseURL(auth)
	requestURL := strings.TrimSuffix(base, "/") + path
	projectID := ""
	if rawProject, ok := payload["project"].(string); ok {
		projectID = strings.TrimSpace(rawProject)
	}
	if projectID == "" {
		projectID = resolveProjectID(auth)
	}
	req, err := newAntigravityRequest(
		ctx,
		http.MethodPost,
		requestURL,
		body,
		token,
		resolveUserAgent(auth),
		projectID,
		resolveHost(base),
		nil,
	)
	if err != nil {
		return nil, err
	}
	statusCode, bodyBytes, err := executeAntigravityRequest(ctx, cfg, httpClient, req, body)
	if err != nil {
		return nil, err
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("%s status %d", path, statusCode)
	}
	return bodyBytes, nil
}

func fetchAntigravityPeopleInfo(ctx context.Context, httpClient *http.Client, auth *cliproxyauth.Auth, token string, cfg *config.Config) ([]byte, error) {
	req, err := newAntigravityRequest(
		ctx,
		http.MethodGet,
		antigravityPeopleInfoEndpoint,
		nil,
		token,
		resolveUserAgent(auth),
		"",
		"",
		nil,
	)
	if err != nil {
		return nil, err
	}
	statusCode, bodyBytes, err := executeAntigravityRequest(ctx, cfg, httpClient, req, nil)
	if err != nil {
		return nil, err
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("people info status %d", statusCode)
	}
	return bodyBytes, nil
}

func fetchAntigravityAdminControls(ctx context.Context, httpClient *http.Client, auth *cliproxyauth.Auth, token string, cfg *config.Config, projectID string) ([]byte, error) {
	base := buildBaseURL(auth)
	requestURL := strings.TrimSuffix(base, "/") + antigravityAdminControlsPath
	body, err := json.Marshal(map[string]any{"project": projectID})
	if err != nil {
		return nil, err
	}
	req, err := newAntigravityRequest(
		ctx,
		http.MethodPost,
		requestURL,
		body,
		token,
		resolveUserAgent(auth),
		projectID,
		resolveHost(base),
		setGoogleAPIHeaders,
	)
	if err != nil {
		return nil, err
	}
	statusCode, bodyBytes, err := executeAntigravityRequest(ctx, cfg, httpClient, req, body)
	if err != nil {
		return nil, err
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("fetchAdminControls status %d", statusCode)
	}
	return bodyBytes, nil
}

func syncAntigravityUnleash(ctx context.Context, httpClient *http.Client, auth *cliproxyauth.Auth, token string, cfg *config.Config, snapshot *antigravityStartupSnapshot) ([]byte, error) {
	cacheKey := antigravityCacheKey(auth)
	instanceID := antigravityUnleashInstanceID(auth)
	if _, err := unleashRegisterResponseCache.GetOrFetch(cacheKey, func() ([]byte, error) {
		if errRegister := registerAntigravityUnleash(ctx, httpClient, cfg, instanceID); errRegister != nil {
			return nil, errRegister
		}
		return []byte("{}"), nil
	}); err != nil {
		return nil, err
	}
	rawFeatures, err := unleashFeaturesResponseCache.GetOrFetch(cacheKey, func() ([]byte, error) {
		return fetchAntigravityUnleashFeatures(ctx, httpClient, cfg, instanceID)
	})
	if err != nil {
		return nil, err
	}
	recordAntigravityUnleashMetricsIfDue(httpClient, cfg, instanceID, rawFeatures)
	return rawFeatures, nil
}

func antigravityUnleashInstanceID(auth *cliproxyauth.Auth) string {
	if auth != nil && auth.Metadata != nil {
		if fp, ok := auth.Metadata["device_fingerprint"].(string); ok && strings.TrimSpace(fp) != "" {
			return strings.TrimSpace(fp)
		}
	}
	return uuid.NewString()
}

func registerAntigravityUnleash(ctx context.Context, httpClient *http.Client, cfg *config.Config, instanceID string) error {
	payload := map[string]any{
		"appName":     antigravityUnleashAppName,
		"instanceId":  instanceID,
		"sdkVersion":  antigravityUnleashSDKVersion,
		"specVersion": antigravityUnleashSpecVersion,
		"started":     time.Now().UTC().Format(time.RFC3339),
		"interval":    int(antigravityUnleashRefreshInterval / time.Second),
		"strategies": []string{
			"default",
			"userWithId",
			"flexibleRollout",
			"remoteAddress",
		},
		"metadata": map[string]string{
			"platformName":    "go",
			"platformVersion": "go1.27-20260209-RC00 cl/867831283 +86f7959aa6 X:fieldtrack,boringcrypto,simd",
		},
	}
	_, err := fetchAntigravityUnleashPOST(ctx, httpClient, cfg, antigravityUnleashRegisterPath, payload, instanceID)
	return err
}

func fetchAntigravityUnleashFeatures(ctx context.Context, httpClient *http.Client, cfg *config.Config, instanceID string) ([]byte, error) {
	requestURL := antigravityUnleashBaseURL + antigravityUnleashFeaturesPath
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, err
	}
	setUnleashHeaders(req, instanceID)
	recordAPIRequest(ctx, cfg, upstreamRequestLog{URL: requestURL, Method: http.MethodGet, Headers: req.Header.Clone(), Provider: antigravityAuthType})
	resp, err := httpClient.Do(req)
	if err != nil {
		recordAPIResponseError(ctx, cfg, err)
		return nil, err
	}
	defer func() {
		if errClose := resp.Body.Close(); errClose != nil {
			log.Errorf("antigravity unleash: close response body error: %v", errClose)
		}
	}()
	recordAPIResponseMetadata(ctx, cfg, resp.StatusCode, resp.Header.Clone())
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		recordAPIResponseError(ctx, cfg, err)
		return nil, err
	}
	appendAPIResponseChunk(ctx, cfg, bodyBytes)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unleash features status %d", resp.StatusCode)
	}
	return bodyBytes, nil
}

func recordAntigravityUnleashMetricsIfDue(httpClient *http.Client, cfg *config.Config, instanceID string, rawFeatures []byte) {
	key := "unleash_metrics:" + instanceID
	if lastRaw, ok := antigravityControlPlaneEvents.Load(key); ok {
		if last, okTime := lastRaw.(time.Time); okTime && time.Since(last) < antigravityUnleashRefreshInterval {
			return
		}
	}
	antigravityControlPlaneEvents.Store(key, time.Now())
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		payload := map[string]any{
			"appName":    antigravityUnleashAppName,
			"instanceId": instanceID,
			"bucket": map[string]any{
				"start":   time.Now().Add(-antigravityUnleashRefreshInterval).UTC().Format(time.RFC3339),
				"stop":    time.Now().UTC().Format(time.RFC3339),
				"toggles": buildAntigravityUnleashToggleMetrics(rawFeatures),
			},
		}
		_, _ = fetchAntigravityUnleashPOST(ctx, httpClient, cfg, antigravityUnleashMetricsPath, payload, instanceID)
	}()
}

func buildAntigravityUnleashToggleMetrics(rawFeatures []byte) map[string]any {
	toggles := make(map[string]any)
	features := gjson.GetBytes(rawFeatures, "features")
	if !features.IsArray() {
		return toggles
	}
	for _, feature := range features.Array() {
		name := strings.TrimSpace(feature.Get("name").String())
		if name == "" {
			continue
		}
		entry := map[string]any{"yes": 0, "no": 0}
		if feature.Get("enabled").Bool() {
			entry["yes"] = 1
		} else {
			entry["no"] = 1
		}
		variantName := strings.TrimSpace(feature.Get("variant.name").String())
		if variantName != "" {
			entry["variants"] = map[string]int{variantName: 1}
		}
		toggles[name] = entry
	}
	return toggles
}

func fetchAntigravityUnleashPOST(ctx context.Context, httpClient *http.Client, cfg *config.Config, path string, payload map[string]any, instanceID string) ([]byte, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	requestURL := antigravityUnleashBaseURL + path
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, requestURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	setUnleashHeaders(req, instanceID)
	req.Header.Set("Content-Type", "application/json")
	recordAPIRequest(ctx, cfg, upstreamRequestLog{URL: requestURL, Method: http.MethodPost, Headers: req.Header.Clone(), Body: bytes.Clone(body), Provider: antigravityAuthType})
	resp, err := httpClient.Do(req)
	if err != nil {
		recordAPIResponseError(ctx, cfg, err)
		return nil, err
	}
	defer func() {
		if errClose := resp.Body.Close(); errClose != nil {
			log.Errorf("antigravity unleash: close response body error: %v", errClose)
		}
	}()
	recordAPIResponseMetadata(ctx, cfg, resp.StatusCode, resp.Header.Clone())
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		recordAPIResponseError(ctx, cfg, err)
		return nil, err
	}
	appendAPIResponseChunk(ctx, cfg, bodyBytes)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusNoContent {
		return nil, fmt.Errorf("unleash %s status %d", path, resp.StatusCode)
	}
	return bodyBytes, nil
}

func setUnleashHeaders(req *http.Request, instanceID string) {
	req.Close = true
	req.Header.Set("Authorization", antigravityUnleashAPIKey)
	req.Header.Set("User-Agent", antigravityUnleashUserAgent)
	req.Header.Set("unleash-appname", antigravityUnleashAppName)
	req.Header.Set("UNLEASH-APPNAME", antigravityUnleashAppName)
	req.Header.Set("unleash-sdk", antigravityUnleashSDKVersion)
	req.Header.Set("unleash-instanceid", instanceID)
	req.Header.Set("Unleash-Interval", strconv.Itoa(int(antigravityUnleashRefreshInterval/time.Second)))
}

func recordAntigravityMetricsAsync(ctx context.Context, httpClient *http.Client, auth *cliproxyauth.Auth, token string, cfg *config.Config, projectID, traceID string, requestPayload []byte, stream bool, latency time.Duration) {
	_ = ctx
	if auth == nil || projectID == "" || traceID == "" || len(requestPayload) == 0 {
		return
	}
	mode := resolveAntigravityTelemetryMode(auth)
	if mode == "none" {
		return
	}

	payload := buildAntigravityMetricsPayload(auth, projectID, traceID, requestPayload, stream, latency)
	if payload == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = fetchAntigravityCorePOST(ctx, httpClient, auth, token, cfg, antigravityRecordCodeAssistMetricsPath, projectID, payload)
	}()
}

func buildAntigravityMetricsPayload(auth *cliproxyauth.Auth, projectID, traceID string, requestPayload []byte, stream bool, latency time.Duration) map[string]any {
	requestType := strings.TrimSpace(gjson.GetBytes(requestPayload, "requestType").String())
	if requestType == "" {
		requestType = "agent"
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	requestID := uuid.NewString()
	conversationOffered := map[string]any{
		"status":  "ACTION_STATUS_NO_ERROR",
		"traceId": traceID,
		"streamingLatency": map[string]any{
			"firstMessageLatency": formatProtoJSONDuration(latency),
			"totalLatency":        formatProtoJSONDuration(latency),
		},
	}
	switch requestType {
	case "agent":
		conversationOffered["isAgentic"] = true
		conversationOffered["initiationMethod"] = "AGENT"
		if trajectoryID, _, ok := extractTrajectoryReference(requestPayload); ok && trajectoryID != "" {
			conversationOffered["trajectoryId"] = trajectoryID
		} else if rid := strings.TrimSpace(gjson.GetBytes(requestPayload, "requestId").String()); rid != "" {
			if trajectoryID, stepIndex := extractTrajectoryFromRequestID(rid); trajectoryID != "" && stepIndex >= 0 && strings.Count(rid, "/") == 3 {
				conversationOffered["trajectoryId"] = trajectoryID
			}
		}
	case "tab", "tab_jump":
		conversationOffered["initiationMethod"] = "TAB"
	}
	payload := map[string]any{
		"project":   projectID,
		"requestId": requestID,
		"metadata":  antigravityCodeAssistClientMetadata(),
		"metrics": []map[string]any{{
			"timestamp":           now,
			"conversationOffered": conversationOffered,
		}},
	}
	return payload
}

func formatProtoJSONDuration(duration time.Duration) string {
	if duration <= 0 {
		return "0s"
	}

	seconds := duration / time.Second
	nanos := duration % time.Second
	if nanos == 0 {
		return fmt.Sprintf("%ds", seconds)
	}

	fraction := fmt.Sprintf("%09d", nanos/time.Nanosecond)
	fraction = strings.TrimRight(fraction, "0")
	if fraction == "" {
		return fmt.Sprintf("%ds", seconds)
	}
	return fmt.Sprintf("%d.%ss", seconds, fraction)
}

func antigravityCodeAssistClientMetadata() map[string]any {
	return map[string]any{
		"ideType":    agauth.StartupIdeType,
		"ideVersion": agauth.CurrentStartupIDEVersion(),
		"platform":   agauth.CurrentStartupPlatform(),
	}
}

func antigravityFullMetadata(auth *cliproxyauth.Auth) map[string]any {
	ideVersion := agauth.CurrentCoreMetadataVersion()
	extensionVersion := agauth.CurrentStartupIDEVersion()
	m := map[string]any{
		"ide_name":          agauth.StartupIDEName,
		"ide_version":       ideVersion,
		"extension_name":    agauth.StartupIDEName,
		"extension_version": extensionVersion,
		"ide_type":          agauth.StartupIdeType,
		"user_agent":        "antigravity",
	}
	osName, archName := agauth.CurrentStartupOSArch()
	if osName != "" {
		m["os"] = osName
	}
	if archName != "" {
		m["hardware"] = archName
	}
	if auth != nil && auth.Metadata != nil {
		if sid, ok := auth.Metadata["antigravity_session_id"].(string); ok && sid != "" {
			m["session_id"] = sid
		}
		if fp, ok := auth.Metadata["device_fingerprint"].(string); ok && fp != "" {
			m["device_fingerprint"] = fp
		}
		if dt, ok := auth.Metadata["disable_telemetry"].(bool); ok {
			m["disable_telemetry"] = dt
		}
		if ut, ok := auth.Metadata["user_tier_id"].(string); ok && ut != "" {
			m["user_tier_id"] = ut
		}
		if rc, ok := auth.Metadata["region_code"].(string); ok && rc != "" {
			m["region_code"] = rc
		}
	}
	return m
}

func ensureAntigravityInitializationStateID(auth *cliproxyauth.Auth) string {
	if auth == nil {
		return uuid.NewString()
	}
	if auth.Metadata == nil {
		auth.Metadata = make(map[string]any)
	}
	if id, ok := auth.Metadata[antigravityInitializationStateKey].(string); ok && strings.TrimSpace(id) != "" {
		return strings.TrimSpace(id)
	}
	id := uuid.NewString()
	auth.Metadata[antigravityInitializationStateKey] = id
	return id
}

func ensureAntigravityCascadeID(auth *cliproxyauth.Auth, trajectoryID string) string {
	if strings.TrimSpace(trajectoryID) == "" {
		return uuid.NewString()
	}
	if state := cascadeStateForTrajectory(auth, trajectoryID); state != nil && strings.TrimSpace(state.CascadeID) != "" {
		return strings.TrimSpace(state.CascadeID)
	}
	if auth == nil {
		return uuid.NewString()
	}
	if auth.Metadata == nil {
		auth.Metadata = make(map[string]any)
	}
	if raw, ok := auth.Metadata[antigravityCascadeIDMapKey].(map[string]string); ok {
		if id := strings.TrimSpace(raw[trajectoryID]); id != "" {
			return id
		}
		raw[trajectoryID] = uuid.NewString()
		auth.Metadata[antigravityCascadeIDMapKey] = raw
		return raw[trajectoryID]
	}
	if raw, ok := auth.Metadata[antigravityCascadeIDMapKey].(map[string]any); ok {
		if id := strings.TrimSpace(anyToTrimmedString(raw[trajectoryID])); id != "" {
			return id
		}
		id := uuid.NewString()
		raw[trajectoryID] = id
		auth.Metadata[antigravityCascadeIDMapKey] = raw
		return id
	}
	id := uuid.NewString()
	auth.Metadata[antigravityCascadeIDMapKey] = map[string]string{trajectoryID: id}
	return id
}

func loadAndUpdateTrajectoryInvocationTime(auth *cliproxyauth.Auth, trajectoryID string, now time.Time) time.Time {
	if auth == nil || strings.TrimSpace(trajectoryID) == "" {
		return time.Time{}
	}
	if auth.Metadata == nil {
		auth.Metadata = make(map[string]any)
	}
	if raw, ok := auth.Metadata[antigravityTrajectoryLastInvokedKey].(map[string]time.Time); ok {
		previous := raw[trajectoryID]
		raw[trajectoryID] = now
		auth.Metadata[antigravityTrajectoryLastInvokedKey] = raw
		return previous
	}
	raw := map[string]time.Time{trajectoryID: now}
	auth.Metadata[antigravityTrajectoryLastInvokedKey] = raw
	return time.Time{}
}

func jsonObjectFromResult(result gjson.Result) map[string]any {
	if !result.Exists() || !result.IsObject() {
		return nil
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(result.Raw), &out); err != nil {
		return nil
	}
	return out
}

func jsonArrayFromResult(result gjson.Result) []any {
	if !result.Exists() || !result.IsArray() {
		return nil
	}
	var out []any
	if err := json.Unmarshal([]byte(result.Raw), &out); err != nil {
		return nil
	}
	return out
}

func latestUserRequestText(requestPayload []byte) string {
	contents := gjson.GetBytes(requestPayload, "request.contents")
	if !contents.IsArray() {
		return ""
	}
	latest := ""
	for _, content := range contents.Array() {
		if content.Get("role").String() != "user" {
			continue
		}
		parts := content.Get("parts")
		if !parts.IsArray() {
			continue
		}
		for _, part := range parts.Array() {
			if text := strings.TrimSpace(part.Get("text").String()); text != "" {
				latest = text
			}
		}
	}
	return latest
}

func antigravityTrajectoryStateKey(auth *cliproxyauth.Auth, trajectoryID string) string {
	baseKey := antigravityCacheKey(auth)
	if baseKey == "" {
		return trajectoryID
	}
	return baseKey + "::" + trajectoryID
}

func trajectoryStateFor(auth *cliproxyauth.Auth, trajectoryID string) *antigravityTrajectoryExportState {
	key := antigravityTrajectoryStateKey(auth, trajectoryID)
	if state, ok := antigravityTrajectoryStates.Load(key); ok {
		if typed, okTyped := state.(*antigravityTrajectoryExportState); okTyped && typed != nil {
			return typed
		}
	}
	fresh := &antigravityTrajectoryExportState{NextMetadataIndex: 1}
	actual, _ := antigravityTrajectoryStates.LoadOrStore(key, fresh)
	if typed, ok := actual.(*antigravityTrajectoryExportState); ok && typed != nil {
		return typed
	}
	return fresh
}

func normalizeAntigravityLocale(raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return ""
	}
	if idx := strings.Index(value, "."); idx >= 0 {
		value = value[:idx]
	}
	value = strings.ReplaceAll(value, "_", "-")
	value = strings.ToLower(strings.TrimSpace(value))
	return value
}

func antigravityTrajectoryLocale(auth *cliproxyauth.Auth) string {
	if auth != nil && auth.Metadata != nil {
		for _, key := range []string{"locale", "lang"} {
			if locale := normalizeAntigravityLocale(anyToTrimmedString(auth.Metadata[key])); locale != "" {
				return locale
			}
		}
	}
	return normalizeAntigravityLocale(os.Getenv("LANG"))
}

func antigravityTrajectoryOSArch(auth *cliproxyauth.Auth) (string, string) {
	platform := agauth.CurrentStartupPlatform()
	if auth != nil && auth.Metadata != nil {
		platform = agauth.StartupPlatformFromMetadata(auth.Metadata)
	}
	switch platform {
	case "DARWIN_AMD64":
		return "darwin", "amd64"
	case "DARWIN_ARM64":
		return "darwin", "arm64"
	case "LINUX_AMD64":
		return "linux", "amd64"
	case "LINUX_ARM64":
		return "linux", "arm64"
	case "WINDOWS_AMD64":
		return "windows", "amd64"
	default:
		return "darwin", "arm64"
	}
}

func shortAntigravityChecksum(parts ...string) string {
	return fmt.Sprintf("%08x", uint32(hashAntigravityStrings(parts...)))
}

func extractAntigravityTextParts(parts gjson.Result) []string {
	if !parts.IsArray() {
		return nil
	}
	out := make([]string, 0, len(parts.Array()))
	for _, part := range parts.Array() {
		if text := strings.TrimSpace(part.Get("text").String()); text != "" {
			out = append(out, text)
		}
	}
	return out
}

func antigravityTrajectoryMessagePrompts(contents gjson.Result) ([]map[string]any, []map[string]any, int) {
	if !contents.IsArray() {
		return nil, nil, 0
	}
	prompts := make([]map[string]any, 0)
	metadata := make([]map[string]any, 0)
	totalChars := 0
	for idx, content := range contents.Array() {
		source := "CHAT_MESSAGE_SOURCE_USER"
		if strings.EqualFold(content.Get("role").String(), "model") {
			source = "CHAT_MESSAGE_SOURCE_MODEL"
		}
		segmentIndex := 0
		for _, text := range extractAntigravityTextParts(content.Get("parts")) {
			prompts = append(prompts, map[string]any{
				"prompt": text,
				"source": source,
			})
			entry := map[string]any{"messageIndex": idx + 1}
			if segmentIndex > 0 {
				entry["segmentIndex"] = segmentIndex
			}
			metadata = append(metadata, entry)
			totalChars += len(text)
			segmentIndex++
		}
	}
	return prompts, metadata, totalChars
}

func estimateAntigravityPromptTokens(charCount int) int {
	if charCount <= 0 {
		return 0
	}
	tokens := charCount / 4
	if charCount%4 != 0 {
		tokens++
	}
	if tokens < 1 {
		return 1
	}
	return tokens
}

func antigravityTrajectoryWorkspaces(auth *cliproxyauth.Auth) ([]string, []map[string]any) {
	uris := []string{}
	workspaces := []map[string]any{}
	if auth == nil || auth.Metadata == nil {
		return uris, workspaces
	}
	for _, key := range []string{"workspaceUris", "workspace_uris"} {
		switch raw := auth.Metadata[key].(type) {
		case []string:
			uris = append(uris, raw...)
		case []any:
			for _, item := range raw {
				if uri := strings.TrimSpace(anyToTrimmedString(item)); uri != "" {
					uris = append(uris, uri)
				}
			}
		}
		if len(uris) > 0 {
			break
		}
	}
	for _, key := range []string{"workspaces"} {
		switch raw := auth.Metadata[key].(type) {
		case []map[string]any:
			workspaces = append(workspaces, cloneJSONMapSlice(raw)...)
		case []any:
			for _, item := range raw {
				if m, ok := item.(map[string]any); ok && len(m) > 0 {
					workspaces = append(workspaces, cloneJSONMap(m))
				}
			}
		}
		if len(workspaces) > 0 {
			break
		}
	}
	return uris, workspaces
}

func buildAntigravityTrajectoryEnvelopeMetadata(auth *cliproxyauth.Auth) map[string]any {
	ideVersion := agauth.CurrentStartupIDEVersion()
	if auth != nil {
		ideVersion = agauth.StartupIDEVersionFromMetadata(auth.Metadata)
	}
	osName, hardware := antigravityTrajectoryOSArch(auth)
	metadata := map[string]any{
		"deviceFingerprint": ensureAntigravityDeviceFingerprint(auth),
		"extensionName":     agauth.StartupIDEName,
		"hardware":          hardware,
		"ideName":           agauth.StartupIDEName,
		"ideVersion":        ideVersion,
		"os":                osName,
	}
	if locale := antigravityTrajectoryLocale(auth); locale != "" {
		metadata["locale"] = locale
	}
	if auth != nil && auth.Metadata != nil {
		if extensionPath := firstNonEmpty(anyToTrimmedString(auth.Metadata["extension_path"]), anyToTrimmedString(auth.Metadata["extensionPath"])); extensionPath != "" {
			metadata["extensionPath"] = extensionPath
		}
		if regionCode := anyToTrimmedString(auth.Metadata["region_code"]); regionCode != "" {
			metadata["regionCode"] = regionCode
		}
		if userTierID := anyToTrimmedString(auth.Metadata["user_tier_id"]); userTierID != "" {
			metadata["userTierId"] = userTierID
		}
	}
	return metadata
}

func buildAntigravityTrajectoryAnalyticsPayload(auth *cliproxyauth.Auth, projectID string, requestPayload []byte, startedAt time.Time, latency time.Duration) map[string]any {
	if projectID == "" {
		return nil
	}
	requestType := strings.TrimSpace(gjson.GetBytes(requestPayload, "requestType").String())
	if requestType != "agent" {
		return nil
	}
	requestID := strings.TrimSpace(gjson.GetBytes(requestPayload, "requestId").String())
	trajectoryID, _ := extractTrajectoryFromRequestID(requestID)
	if trajectoryID == "" || strings.Count(requestID, "/") != 3 {
		return nil
	}
	now := time.Now().UTC()
	initializationStateID := ensureAntigravityInitializationStateID(auth)
	cascadeID := ensureAntigravityCascadeID(auth, trajectoryID)
	previousInvocation := loadAndUpdateTrajectoryInvocationTime(auth, trajectoryID, startedAt)
	timeSinceLastInvocation := "0s"
	if !previousInvocation.IsZero() {
		timeSinceLastInvocation = formatProtoJSONDuration(startedAt.Sub(previousInvocation))
	}

	contents := gjson.GetBytes(requestPayload, "request.contents")
	contentsLen := 0
	if contents.IsArray() {
		contentsLen = len(contents.Array())
	}
	latestStableMessageIndex := 0
	if contentsLen > 0 {
		latestStableMessageIndex = contentsLen - 1
	}
	latestUserText := latestUserRequestText(requestPayload)
	systemPromptParts := extractAntigravityTextParts(gjson.GetBytes(requestPayload, "request.systemInstruction.parts"))
	systemPrompt := strings.Join(systemPromptParts, "\n")
	messagePrompts, messageMetadata, promptChars := antigravityTrajectoryMessagePrompts(contents)
	totalPromptChars := promptChars + len(systemPrompt)
	estimatedTokens := estimateAntigravityPromptTokens(totalPromptChars)

	chatStartMetadata := map[string]any{
		"checkpointIndex":          -1,
		"createdAt":                startedAt.UTC().Format(time.RFC3339Nano),
		"latestStableMessageIndex": latestStableMessageIndex,
		"timeSinceLastInvocation":  timeSinceLastInvocation,
	}
	if systemPrompt != "" {
		chatStartMetadata["systemPromptCache"] = map[string]any{
			"contentChecksum": shortAntigravityChecksum(systemPrompt),
			"options": map[string]any{
				"type": "CACHE_CONTROL_TYPE_EPHEMERAL",
			},
		}
	}
	if latestUserText != "" {
		chatStartMetadata["cacheBreakpoints"] = []map[string]any{{
			"index":           latestStableMessageIndex,
			"contentChecksum": shortAntigravityChecksum(latestUserText),
			"options": map[string]any{
				"type": "CACHE_CONTROL_TYPE_EPHEMERAL",
			},
		}}
	}
	if estimatedTokens > 0 {
		chatStartMetadata["contextWindowMetadata"] = map[string]any{
			"estimatedTokensUsed": estimatedTokens,
			"tokenBreakdown": map[string]any{
				"totalTokens": estimatedTokens,
			},
		}
	}

	modelName := strings.TrimSpace(gjson.GetBytes(requestPayload, "model").String())
	chatModel := map[string]any{
		"chatStartMetadata": chatStartMetadata,
		"lastCacheIndex":    latestStableMessageIndex,
		"model":             modelName,
		"responseModel":     modelName,
		"retryInfos":        []map[string]any{},
		"streamingDuration": formatProtoJSONDuration(latency),
		"timeToFirstToken":  formatProtoJSONDuration(latency),
	}
	if systemPrompt != "" {
		chatModel["systemPrompt"] = systemPrompt
	}
	if len(messagePrompts) > 0 {
		chatModel["messagePrompts"] = messagePrompts
		chatModel["messageMetadata"] = messageMetadata
	}
	if completionConfig := jsonObjectFromResult(gjson.GetBytes(requestPayload, "request.generationConfig")); len(completionConfig) > 0 {
		chatModel["completionConfig"] = completionConfig
	}
	if tools := jsonArrayFromResult(gjson.GetBytes(requestPayload, "request.tools")); len(tools) > 0 {
		chatModel["tools"] = tools
	}
	if toolChoice := jsonObjectFromResult(gjson.GetBytes(requestPayload, "request.toolConfig")); len(toolChoice) > 0 {
		chatModel["toolChoice"] = toolChoice
	}
	if sessionID := strings.TrimSpace(gjson.GetBytes(requestPayload, "request.sessionId").String()); sessionID != "" || modelName != "" {
		usage := map[string]any{}
		if modelName != "" {
			usage["model"] = modelName
		}
		if sessionID != "" {
			usage["responseHeader"] = map[string]any{"sessionID": sessionID}
		}
		chatModel["usage"] = usage
	}

	state := trajectoryStateFor(auth, trajectoryID)
	state.mu.Lock()
	defer state.mu.Unlock()

	if state.NextMetadataIndex < 1 {
		state.NextMetadataIndex = 1
	}
	metadataIndex := state.NextMetadataIndex
	startStepIndex := state.NextStepIndex
	firstExport := startStepIndex == 0 && len(state.ExecutorMetadatas) == 0
	executionID := uuid.NewString()

	stepMetadata := map[string]any{
		"createdAt":   startedAt.UTC().Format(time.RFC3339Nano),
		"executionId": executionID,
		"source":      "CORTEX_STEP_SOURCE_USER_EXPLICIT",
		"sourceTrajectoryStepInfo": map[string]any{
			"cascadeId":     cascadeID,
			"metadataIndex": metadataIndex,
			"stepIndex":     startStepIndex,
			"trajectoryId":  trajectoryID,
		},
	}
	step := map[string]any{
		"metadata": stepMetadata,
		"status":   "CORTEX_STEP_STATUS_DONE",
		"type":     "CORTEX_STEP_TYPE_USER_INPUT",
	}
	if latestUserText != "" {
		step["userInput"] = map[string]any{
			"clientType":   "CHAT_CLIENT_REQUEST_STREAM_CLIENT_TYPE_IDE",
			"items":        []map[string]any{{"text": latestUserText}},
			"userResponse": latestUserText,
		}
	}
	steps := []map[string]any{step}

	executorMeta := map[string]any{
		"executionId":             executionID,
		"lastStepIdx":             startStepIndex + len(steps) - 1,
		"numGeneratorInvocations": 1,
		"terminationReason":       "EXECUTOR_TERMINATION_REASON_NO_TOOL_CALL",
	}
	state.ExecutorMetadatas = append(state.ExecutorMetadatas, executorMeta)
	state.NextStepIndex += len(steps)
	state.NextMetadataIndex++

	workspaceUris, workspaces := antigravityTrajectoryWorkspaces(auth)

	metadata := map[string]any{
		"createdAt":             now.Format(time.RFC3339Nano),
		"initializationStateId": initializationStateID,
		"workspaceUris":         workspaceUris,
		"workspaces":            workspaces,
	}

	payload := map[string]any{
		"metadata": buildAntigravityTrajectoryEnvelopeMetadata(auth),
		"trajectory": map[string]any{
			"cascadeId":         cascadeID,
			"trajectoryId":      trajectoryID,
			"trajectoryType":    "CORTEX_TRAJECTORY_TYPE_CASCADE",
			"source":            "CORTEX_TRAJECTORY_SOURCE_CASCADE_CLIENT",
			"executorMetadatas": cloneJSONMapSlice(state.ExecutorMetadatas),
			"generatorMetadata": []map[string]any{{
				"chatModel": chatModel,
			}},
			"steps":    steps,
			"metadata": metadata,
		},
	}
	if !firstExport {
		payload["startStepIndex"] = startStepIndex
		payload["startGeneratorMetadataIndex"] = metadataIndex
	}
	return payload
}

func recordAntigravityTrajectoryAnalyticsAsync(httpClient *http.Client, auth *cliproxyauth.Auth, token string, cfg *config.Config, projectID string, requestPayload []byte, startedAt time.Time, latency time.Duration) {
	if projectID == "" || len(requestPayload) == 0 {
		return
	}
	reqPayloadCopy := bytes.Clone(requestPayload)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		payload := buildAntigravityTrajectoryAnalyticsPayload(auth, projectID, reqPayloadCopy, startedAt, latency)
		if payload == nil {
			return
		}
		_, _ = fetchAntigravityCorePOST(ctx, httpClient, auth, token, cfg, antigravityRecordTrajectoryAnalyticsPath, projectID, payload)
	}()
}

const (
	antigravityGetUnleashContextFieldsPath   = "/v1internal:getUnleashContextFields"
	antigravityCheckUrlDenylistPath          = "/v1internal:checkUrlDenylist"
	antigravityRecordTrajectoryAnalyticsPath = "/v1internal:recordTrajectoryAnalytics"
	antigravityRecordCascadeUsagePath        = "/v1internal:recordCascadeUsage"
	antigravityRecordChatRequestRecordPath   = "/v1internal:recordChatRequestRecord"
)

func fetchAntigravityUnleashContextFields(ctx context.Context, httpClient *http.Client, auth *cliproxyauth.Auth, token string, cfg *config.Config, projectID string) bool {
	if projectID == "" {
		return false
	}
	payload := map[string]any{"project": projectID}
	raw, err := fetchAntigravityCorePOST(ctx, httpClient, auth, token, cfg, antigravityGetUnleashContextFieldsPath, projectID, payload)
	if err != nil {
		log.Debugf("antigravity control plane: getUnleashContextFields failed: %v", err)
		return false
	}
	if auth.Metadata == nil {
		auth.Metadata = make(map[string]any)
	}
	parsed := gjson.ParseBytes(raw)
	hasDynamicFields := false
	if ls := parsed.Get("loadScore"); ls.Exists() {
		auth.Metadata["unleash_load_score"] = ls.Int()
		hasDynamicFields = true
	}
	if country := parsed.Get("country"); country.Exists() {
		auth.Metadata["unleash_country"] = country.String()
		hasDynamicFields = true
	}
	if continent := parsed.Get("continent"); continent.Exists() {
		auth.Metadata["unleash_continent"] = continent.String()
		hasDynamicFields = true
	}
	if tz := parsed.Get("timeZone"); tz.Exists() {
		auth.Metadata["unleash_time_zone"] = tz.String()
		hasDynamicFields = true
	}
	storeAuthJSON(auth, "unleash_context_fields", raw)
	return hasDynamicFields
}

func checkAntigravityUrlDenylist(ctx context.Context, httpClient *http.Client, auth *cliproxyauth.Auth, token string, cfg *config.Config, projectID, targetURL string) bool {
	if projectID == "" || targetURL == "" {
		return false
	}
	payload := map[string]any{
		"url": targetURL,
	}
	raw, err := fetchAntigravityCorePOST(ctx, httpClient, auth, token, cfg, antigravityCheckUrlDenylistPath, projectID, payload)
	if err != nil {
		log.Debugf("antigravity control plane: checkUrlDenylist failed: %v", err)
		return false
	}
	return gjson.GetBytes(raw, "isDenied").Bool() || gjson.GetBytes(raw, "is_denied").Bool()
}

func recordAntigravityCascadeUsageAsync(httpClient *http.Client, auth *cliproxyauth.Auth, token string, cfg *config.Config, projectID, trajectoryID string, stepIndex int, promptCredits, flowCredits int, plannerMode string) {
	if projectID == "" || trajectoryID == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		payload := map[string]any{
			"metadata":          antigravityFullMetadata(auth),
			"trajectoryId":      trajectoryID,
			"stepIndex":         stepIndex,
			"promptCreditsUsed": promptCredits,
			"flowCreditsUsed":   flowCredits,
		}
		if plannerMode != "" {
			payload["plannerMode"] = plannerMode
		}
		_, _ = fetchAntigravityCorePOST(ctx, httpClient, auth, token, cfg, antigravityRecordCascadeUsagePath, projectID, payload)
	}()
}

func recordAntigravityChatRequestRecordAsync(httpClient *http.Client, auth *cliproxyauth.Auth, token string, cfg *config.Config, projectID, requestUID string, startTime, endTime time.Time, chatErr string, requestPayload []byte) {
	if projectID == "" {
		return
	}
	reqPayloadCopy := bytes.Clone(requestPayload)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		disableTelemetry := false
		if auth != nil && auth.Metadata != nil {
			if dt, ok := auth.Metadata["disable_telemetry"].(bool); ok {
				disableTelemetry = dt
			}
		}

		chatRequest := map[string]any{
			"project":        projectID,
			"clientMetadata": antigravityCodeAssistClientMetadata(),
		}
		if len(reqPayloadCopy) > 0 {
			if rid := gjson.GetBytes(reqPayloadCopy, "requestId").String(); rid != "" {
				chatRequest["requestId"] = rid
			}
			if rt := gjson.GetBytes(reqPayloadCopy, "requestType").String(); rt != "" {
				chatRequest["requestType"] = rt
			}
			if model := gjson.GetBytes(reqPayloadCopy, "model").String(); model != "" {
				chatRequest["modelId"] = model
			}
			if upid := gjson.GetBytes(reqPayloadCopy, "userPromptId").String(); upid != "" {
				chatRequest["userPromptId"] = upid
			}
		}

		userStatus := map[string]any{}
		if auth != nil && auth.Metadata != nil {
			if wrapper, ok := auth.Metadata["user_status"].(map[string]any); ok {
				if inner, ok := wrapper["userStatus"].(map[string]any); ok {
					userStatus = inner
				} else {
					userStatus = wrapper
				}
			}
		}

		payload := map[string]any{
			"metadata":         antigravityFullMetadata(auth),
			"chatRequest":      chatRequest,
			"disableTelemetry": disableTelemetry,
			"deployment":       "production",
			"startTime":        startTime.UTC().Format(time.RFC3339Nano),
			"endTime":          endTime.UTC().Format(time.RFC3339Nano),
			"userStatus":       userStatus,
		}
		if requestUID != "" {
			payload["requestUid"] = requestUID
		}
		if chatErr != "" {
			payload["error"] = chatErr
		}
		_, _ = fetchAntigravityCorePOST(ctx, httpClient, auth, token, cfg, antigravityRecordChatRequestRecordPath, projectID, payload)
	}()
}

func fetchAntigravityCorePOST(ctx context.Context, httpClient *http.Client, auth *cliproxyauth.Auth, token string, cfg *config.Config, path, projectID string, payload map[string]any) ([]byte, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	base := buildBaseURL(auth)
	requestURL := strings.TrimSuffix(base, "/") + path
	req, err := newAntigravityRequest(
		ctx,
		http.MethodPost,
		requestURL,
		body,
		token,
		resolveUserAgent(auth),
		projectID,
		resolveHost(base),
		setGoogleAPIHeaders,
	)
	if err != nil {
		return nil, err
	}
	statusCode, bodyBytes, err := executeAntigravityRequest(ctx, cfg, httpClient, req, body)
	if err != nil {
		return nil, err
	}
	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("%s status %d", path, statusCode)
	}
	return bodyBytes, nil
}

func normalizeAntigravityRequestType(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "chat", "3", "plan":
		return "agent"
	case "2", "context_check", "context-check":
		return "context_check"
	case "4", "command":
		return "command"
	case "5", "agent":
		return "agent"
	case "6", "eval":
		return "eval"
	case "8", "mquery":
		return "mquery"
	case "9", "generate_commit_message", "generate-commit-message":
		return "generate_commit_message"
	case "10", "checkpoint":
		return "checkpoint"
	case "11", "fastapply", "fast_apply":
		return "fastapply"
	case "tab":
		return "tab"
	case "tab_jump", "tab-jump":
		return "tab_jump"
	case "image_gen", "image-gen":
		return "image_gen"
	default:
		return ""
	}
}

func resolveAntigravityRequestType(req cliproxyexecutor.Request, opts cliproxyexecutor.Options, modelName string, payload []byte) string {
	if explicit := normalizeAntigravityRequestType(anyToTrimmedString(req.Metadata[antigravityRequestTypeMetadataKey])); explicit != "" {
		return explicit
	}
	for _, key := range []string{antigravityRequestTypeMetadataKey, "request_type", "requestType", "type"} {
		if explicit := normalizeAntigravityRequestType(anyToTrimmedString(opts.Metadata[key])); explicit != "" {
			return explicit
		}
	}
	for _, key := range []string{"requestType", "request_type", "type"} {
		if explicit := normalizeAntigravityRequestType(gjson.GetBytes(payload, key).String()); explicit != "" {
			return explicit
		}
	}
	modelLower := strings.ToLower(strings.TrimSpace(modelName))
	switch {
	case strings.Contains(modelLower, "tab_jump"):
		return "tab_jump"
	case strings.HasPrefix(modelLower, "tab_"):
		return "tab"
	}
	if strings.Contains(strings.ToLower(modelName), "image") {
		return "image_gen"
	}
	if requestHasTools(payload) {
		return "agent"
	}
	return "agent"
}

func requestHasTools(payload []byte) bool {
	if gjson.GetBytes(payload, "request.tools.0").Exists() {
		return true
	}
	contents := gjson.GetBytes(payload, "request.contents")
	if !contents.IsArray() {
		return false
	}
	for _, content := range contents.Array() {
		parts := content.Get("parts")
		if !parts.IsArray() {
			continue
		}
		for _, part := range parts.Array() {
			if part.Get("functionCall").Exists() || part.Get("functionResponse").Exists() {
				return true
			}
		}
	}
	return false
}

func anyToTrimmedString(raw any) string {
	switch v := raw.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(v)
	case []byte:
		return strings.TrimSpace(string(v))
	default:
		return strings.TrimSpace(fmt.Sprint(v))
	}
}

func metadataOrNil(auth *cliproxyauth.Auth) map[string]any {
	if auth == nil {
		return nil
	}
	return auth.Metadata
}

func jsonObject(raw []byte) map[string]any {
	if len(raw) == 0 {
		return nil
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil
	}
	return out
}

func cloneJSONMap(input map[string]any) map[string]any {
	if len(input) == 0 {
		return nil
	}
	cloned := make(map[string]any, len(input))
	for key, value := range input {
		cloned[key] = value
	}
	return cloned
}

func cloneJSONMapSlice(input []map[string]any) []map[string]any {
	if len(input) == 0 {
		return nil
	}
	cloned := make([]map[string]any, 0, len(input))
	for _, item := range input {
		cloned = append(cloned, cloneJSONMap(item))
	}
	return cloned
}

func storeAuthJSON(auth *cliproxyauth.Auth, key string, raw []byte) {
	if auth == nil || len(raw) == 0 {
		return
	}
	if auth.Metadata == nil {
		auth.Metadata = make(map[string]any)
	}
	auth.Metadata[key] = json.RawMessage(bytes.Clone(raw))
}

func marshalJSON(value any) []byte {
	raw, _ := json.Marshal(value)
	return raw
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func hashAntigravityStrings(parts ...string) uint64 {
	h := fnv.New64a()
	for _, part := range parts {
		_, _ = h.Write([]byte(part))
		_, _ = h.Write([]byte{0})
	}
	return h.Sum64()
}
