// Package antigravity provides OAuth2 authentication functionality for the Antigravity provider.
package antigravity

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/router-for-me/antigravity2api/internal/config"
	"github.com/router-for-me/antigravity2api/internal/util"
	log "github.com/sirupsen/logrus"
)

// TokenResponse represents OAuth token response from Google
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

// userInfo represents Google user profile
type userInfo struct {
	Email string `json:"email"`
}

type LoadCodeAssistState struct {
	ProjectID  string
	UserTierID string
	Response   map[string]any
}

type AccountBootstrapState struct {
	DeviceFingerprint string
	SessionID         string
	ProjectID         string
	UserTierID        string
}

const (
	BootstrapPendingMetadataKey  = "bootstrap_pending"
	BootstrapErrorMetadataKey    = "bootstrap_error"
	BootstrapDisabledMetadataKey = "bootstrap_disabled"
)

// AntigravityAuth handles Antigravity OAuth authentication
type AntigravityAuth struct {
	httpClient *http.Client
}

// NewAntigravityAuth creates a new Antigravity auth service.
func NewAntigravityAuth(cfg *config.Config, httpClient *http.Client) *AntigravityAuth {
	if httpClient != nil {
		return &AntigravityAuth{httpClient: httpClient}
	}
	if cfg == nil {
		cfg = &config.Config{}
	}
	return &AntigravityAuth{
		httpClient: util.SetProxy(&cfg.SDKConfig, &http.Client{}),
	}
}

// NewAntigravityAuthWithProxyURL creates an auth service that uses the given
// proxyURL for all HTTP calls (token exchange, user info, loadCodeAssist).
// Falls back to the global config proxy when proxyURL is empty.
func NewAntigravityAuthWithProxyURL(cfg *config.Config, proxyURL string) *AntigravityAuth {
	proxyURL = strings.TrimSpace(proxyURL)
	if proxyURL == "" {
		return NewAntigravityAuth(cfg, nil)
	}
	if cfg == nil {
		cfg = &config.Config{}
	}
	proxyCfg := *cfg
	proxyCfg.ProxyURL = proxyURL
	return &AntigravityAuth{httpClient: util.SetProxy(&proxyCfg.SDKConfig, &http.Client{})}
}

// BuildAuthURL generates the OAuth authorization URL.
func (o *AntigravityAuth) BuildAuthURL(state, redirectURI string) string {
	if strings.TrimSpace(redirectURI) == "" {
		redirectURI = fmt.Sprintf("http://localhost:%d/oauth-callback", CallbackPort)
	}
	params := url.Values{}
	params.Set("access_type", "offline")
	params.Set("client_id", ClientID)
	params.Set("prompt", "consent")
	params.Set("redirect_uri", redirectURI)
	params.Set("response_type", "code")
	params.Set("scope", strings.Join(Scopes, " "))
	params.Set("state", state)
	return AuthEndpoint + "?" + params.Encode()
}

// ExchangeCodeForTokens exchanges authorization code for access and refresh tokens
func (o *AntigravityAuth) ExchangeCodeForTokens(ctx context.Context, code, redirectURI string) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("code", code)
	data.Set("client_id", ClientID)
	data.Set("client_secret", ClientSecret)
	data.Set("redirect_uri", redirectURI)
	data.Set("grant_type", "authorization_code")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, TokenEndpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("antigravity token exchange: create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, errDo := o.httpClient.Do(req)
	if errDo != nil {
		return nil, fmt.Errorf("antigravity token exchange: execute request: %w", errDo)
	}
	defer func() {
		if errClose := resp.Body.Close(); errClose != nil {
			log.Errorf("antigravity token exchange: close body error: %v", errClose)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, errRead := io.ReadAll(io.LimitReader(resp.Body, 8<<10))
		if errRead != nil {
			return nil, fmt.Errorf("antigravity token exchange: read response: %w", errRead)
		}
		body := strings.TrimSpace(string(bodyBytes))
		if body == "" {
			return nil, fmt.Errorf("antigravity token exchange: request failed: status %d", resp.StatusCode)
		}
		return nil, fmt.Errorf("antigravity token exchange: request failed: status %d: %s", resp.StatusCode, body)
	}

	var token TokenResponse
	if errDecode := json.NewDecoder(resp.Body).Decode(&token); errDecode != nil {
		return nil, fmt.Errorf("antigravity token exchange: decode response: %w", errDecode)
	}
	return &token, nil
}

// FetchUserInfo retrieves user email from Google
func (o *AntigravityAuth) FetchUserInfo(ctx context.Context, accessToken string) (string, error) {
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return "", fmt.Errorf("antigravity userinfo: missing access token")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, UserInfoEndpoint, nil)
	if err != nil {
		return "", fmt.Errorf("antigravity userinfo: create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, errDo := o.httpClient.Do(req)
	if errDo != nil {
		return "", fmt.Errorf("antigravity userinfo: execute request: %w", errDo)
	}
	defer func() {
		if errClose := resp.Body.Close(); errClose != nil {
			log.Errorf("antigravity userinfo: close body error: %v", errClose)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, errRead := io.ReadAll(io.LimitReader(resp.Body, 8<<10))
		if errRead != nil {
			return "", fmt.Errorf("antigravity userinfo: read response: %w", errRead)
		}
		body := strings.TrimSpace(string(bodyBytes))
		if body == "" {
			return "", fmt.Errorf("antigravity userinfo: request failed: status %d", resp.StatusCode)
		}
		return "", fmt.Errorf("antigravity userinfo: request failed: status %d: %s", resp.StatusCode, body)
	}
	var info userInfo
	if errDecode := json.NewDecoder(resp.Body).Decode(&info); errDecode != nil {
		return "", fmt.Errorf("antigravity userinfo: decode response: %w", errDecode)
	}
	email := strings.TrimSpace(info.Email)
	if email == "" {
		return "", fmt.Errorf("antigravity userinfo: response missing email")
	}
	return email, nil
}

func parseLoadCodeAssistState(loadResp map[string]any) *LoadCodeAssistState {
	state := &LoadCodeAssistState{Response: loadResp}
	if loadResp == nil {
		return state
	}
	if id, ok := loadResp["cloudaicompanionProject"].(string); ok {
		state.ProjectID = strings.TrimSpace(id)
	}
	if state.ProjectID == "" {
		if projectMap, ok := loadResp["cloudaicompanionProject"].(map[string]any); ok {
			if id, okID := projectMap["id"].(string); okID {
				state.ProjectID = strings.TrimSpace(id)
			}
		}
	}
	if currentTier, ok := loadResp["currentTier"].(map[string]any); ok {
		if id, okID := currentTier["id"].(string); okID {
			state.UserTierID = strings.TrimSpace(id)
		}
	}
	if paidTier, ok := loadResp["paidTier"].(map[string]any); ok {
		if id, okID := paidTier["id"].(string); okID && strings.TrimSpace(id) != "" {
			state.UserTierID = strings.TrimSpace(id)
		}
	}
	if state.UserTierID == "" {
		if tiers, okTiers := loadResp["allowedTiers"].([]any); okTiers {
			for _, rawTier := range tiers {
				tier, okTier := rawTier.(map[string]any)
				if !okTier {
					continue
				}
				if isDefault, okDefault := tier["isDefault"].(bool); okDefault && isDefault {
					if id, okID := tier["id"].(string); okID {
						state.UserTierID = strings.TrimSpace(id)
						break
					}
				}
			}
		}
	}
	return state
}

func bootstrapValidationMessage(loadResp map[string]any) string {
	if loadResp == nil {
		return ""
	}
	raw, ok := loadResp["ineligibleTiers"].([]any)
	if !ok {
		return ""
	}
	for _, item := range raw {
		tier, ok := item.(map[string]any)
		if !ok {
			continue
		}
		for _, key := range []string{"validationErrorMessage", "reasonMessage"} {
			if msg, ok := tier[key].(string); ok && strings.TrimSpace(msg) != "" {
				return strings.TrimSpace(msg)
			}
		}
	}
	return ""
}

func GenerateDeviceFingerprint() string {
	return uuid.NewString()
}

func StableSessionIDFromDeviceFingerprint(deviceFingerprint string) string {
	deviceFingerprint = strings.TrimSpace(deviceFingerprint)
	if deviceFingerprint == "" {
		return ""
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(deviceFingerprint))
	return strconv.FormatUint(h.Sum64(), 10)
}

func metadataString(metadata map[string]any, key string) string {
	if metadata == nil {
		return ""
	}
	raw, ok := metadata[key]
	if !ok {
		return ""
	}
	value, ok := raw.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(value)
}

func metadataBool(metadata map[string]any, key string) bool {
	if metadata == nil {
		return false
	}
	raw, ok := metadata[key]
	if !ok {
		return false
	}
	switch v := raw.(type) {
	case bool:
		return v
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "1", "true", "yes", "on", "enabled":
			return true
		}
	}
	return false
}

func ApplyBootstrapMetadata(metadata map[string]any, state *AccountBootstrapState, err error) {
	if metadata == nil {
		return
	}
	if state != nil {
		if fp := strings.TrimSpace(state.DeviceFingerprint); fp != "" {
			metadata["device_fingerprint"] = fp
		}
		if sid := strings.TrimSpace(state.SessionID); sid != "" {
			metadata["antigravity_session_id"] = sid
		}
		if projectID := strings.TrimSpace(state.ProjectID); projectID != "" {
			metadata["project_id"] = projectID
		}
		if userTierID := strings.TrimSpace(state.UserTierID); userTierID != "" {
			metadata["user_tier_id"] = userTierID
		}
	}
	if err != nil {
		metadata[BootstrapPendingMetadataKey] = true
		metadata[BootstrapErrorMetadataKey] = strings.TrimSpace(err.Error())
		metadata[BootstrapDisabledMetadataKey] = true
		return
	}
	delete(metadata, BootstrapPendingMetadataKey)
	delete(metadata, BootstrapErrorMetadataKey)
	if metadataBool(metadata, BootstrapDisabledMetadataKey) {
		delete(metadata, "disabled")
	}
	delete(metadata, BootstrapDisabledMetadataKey)
}

func IsBootstrapPending(metadata map[string]any) bool {
	return metadataBool(metadata, BootstrapPendingMetadataKey)
}

func BootstrapStatusMessage(metadata map[string]any) string {
	if metadata == nil {
		return ""
	}
	if !IsBootstrapPending(metadata) {
		return ""
	}
	if msg := metadataString(metadata, BootstrapErrorMetadataKey); msg != "" {
		return msg
	}
	return "antigravity account initialization pending"
}

func (o *AntigravityAuth) BootstrapAccountState(ctx context.Context, accessToken string, existing map[string]any) (*AccountBootstrapState, error) {
	state := &AccountBootstrapState{
		DeviceFingerprint: metadataString(existing, "device_fingerprint"),
		SessionID:         metadataString(existing, "antigravity_session_id"),
		ProjectID:         metadataString(existing, "project_id"),
		UserTierID:        metadataString(existing, "user_tier_id"),
	}
	if state.DeviceFingerprint == "" {
		state.DeviceFingerprint = GenerateDeviceFingerprint()
	}
	if state.SessionID == "" {
		state.SessionID = StableSessionIDFromDeviceFingerprint(state.DeviceFingerprint)
	}
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		if strings.TrimSpace(state.ProjectID) == "" {
			return state, fmt.Errorf("antigravity bootstrap: missing access token and project_id")
		}
		return state, nil
	}

	var bootstrapErr error
	var loadState *LoadCodeAssistState
	loadState, err := o.FetchLoadCodeAssistState(ctx, accessToken)
	if err != nil {
		log.Warnf("antigravity: failed to fetch bootstrap loadCodeAssist state: %v", err)
		bootstrapErr = err
	} else if loadState != nil {
		if projectID := strings.TrimSpace(loadState.ProjectID); projectID != "" {
			state.ProjectID = projectID
		}
		if userTierID := strings.TrimSpace(loadState.UserTierID); userTierID != "" {
			state.UserTierID = userTierID
		}
		if state.ProjectID == "" {
			if validationMessage := bootstrapValidationMessage(loadState.Response); validationMessage != "" {
				bootstrapErr = fmt.Errorf("%s", validationMessage)
			}
		}
	}

	if state.ProjectID == "" {
		tierID := state.UserTierID
		if tierID == "" {
			tierID = "legacy-tier"
		}
		projectID, err := o.OnboardUser(ctx, accessToken, tierID)
		if err != nil {
			log.Warnf("antigravity: failed to onboard bootstrap project: %v", err)
			if bootstrapErr == nil {
				bootstrapErr = err
			}
		} else if strings.TrimSpace(projectID) != "" {
			state.ProjectID = strings.TrimSpace(projectID)
		}
	}

	if strings.TrimSpace(state.DeviceFingerprint) == "" {
		return state, fmt.Errorf("antigravity bootstrap: missing device_fingerprint")
	}
	if strings.TrimSpace(state.SessionID) == "" {
		return state, fmt.Errorf("antigravity bootstrap: missing antigravity_session_id")
	}
	if strings.TrimSpace(state.ProjectID) == "" {
		if reason := extractIneligibleReason(loadState); reason != "" {
			return state, fmt.Errorf("%s", reason)
		}
		if bootstrapErr != nil {
			return state, fmt.Errorf("project initialization failed: %w", bootstrapErr)
		}
		return state, fmt.Errorf("missing project_id after loadCodeAssist/onboardUser")
	}

	return state, nil
}

func extractIneligibleReason(loadState *LoadCodeAssistState) string {
	if loadState == nil || loadState.Response == nil {
		return ""
	}
	tiers, ok := loadState.Response["ineligibleTiers"].([]any)
	if !ok || len(tiers) == 0 {
		return ""
	}
	for _, raw := range tiers {
		tier, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		reasonCode, _ := tier["reasonCode"].(string)
		reasonMsg, _ := tier["reasonMessage"].(string)
		validationMsg, _ := tier["validationErrorMessage"].(string)
		if reasonCode == "" {
			continue
		}
		msg := strings.TrimSpace(reasonMsg)
		if msg == "" {
			msg = strings.TrimSpace(validationMsg)
		}
		if msg == "" {
			msg = reasonCode
		}
		return msg
	}
	return ""
}

func (o *AntigravityAuth) executeStartupPOST(ctx context.Context, accessToken, method string, payload map[string]any) ([]byte, int, error) {
	rawBody, errMarshal := json.Marshal(payload)
	if errMarshal != nil {
		return nil, 0, fmt.Errorf("marshal request body: %w", errMarshal)
	}

	endpointURL := fmt.Sprintf("%s/%s:%s", APIEndpoint, APIVersion, method)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpointURL, strings.NewReader(string(rawBody)))
	if err != nil {
		return nil, 0, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", CurrentAPIUserAgent())

	resp, errDo := o.httpClient.Do(req)
	if errDo != nil {
		return nil, 0, fmt.Errorf("execute request: %w", errDo)
	}
	defer func() {
		if errClose := resp.Body.Close(); errClose != nil {
			log.Errorf("antigravity %s: close body error: %v", method, errClose)
		}
	}()

	bodyBytes, errRead := io.ReadAll(resp.Body)
	if errRead != nil {
		return nil, resp.StatusCode, fmt.Errorf("read response: %w", errRead)
	}
	return bodyBytes, resp.StatusCode, nil
}

// FetchLoadCodeAssistState retrieves startup bootstrap state via loadCodeAssist.
func (o *AntigravityAuth) FetchLoadCodeAssistState(ctx context.Context, accessToken string) (*LoadCodeAssistState, error) {
	loadReqBody := map[string]any{
		"metadata": map[string]any{"ideType": StartupIdeType},
	}

	bodyBytes, statusCode, err := o.executeStartupPOST(ctx, accessToken, "loadCodeAssist", loadReqBody)
	if err != nil {
		return nil, err
	}

	if statusCode != http.StatusOK {
		return nil, fmt.Errorf("request failed with status %d: %s", statusCode, strings.TrimSpace(string(bodyBytes)))
	}

	var loadResp map[string]any
	if errDecode := json.Unmarshal(bodyBytes, &loadResp); errDecode != nil {
		return nil, fmt.Errorf("decode response: %w", errDecode)
	}
	return parseLoadCodeAssistState(loadResp), nil
}

// FetchProjectID retrieves the project ID for the authenticated user via loadCodeAssist.
func (o *AntigravityAuth) FetchProjectID(ctx context.Context, accessToken string) (string, error) {
	state, err := o.FetchLoadCodeAssistState(ctx, accessToken)
	if err != nil {
		return "", err
	}
	if state == nil {
		return "", fmt.Errorf("loadCodeAssist returned empty state")
	}

	projectID := strings.TrimSpace(state.ProjectID)

	if projectID == "" {
		tierID := strings.TrimSpace(state.UserTierID)
		if tierID == "" {
			tierID = "legacy-tier"
		}

		projectID, err = o.OnboardUser(ctx, accessToken, tierID)
		if err != nil {
			return "", err
		}
		return projectID, nil
	}

	return projectID, nil
}

// OnboardUser attempts to fetch the project ID via onboardUser by polling for completion
func (o *AntigravityAuth) OnboardUser(ctx context.Context, accessToken, tierID string) (string, error) {
	log.Infof("Antigravity: onboarding user with tier: %s", tierID)
	requestBody := map[string]any{
		"tierId":   tierID,
		"metadata": StartupRequestMetadata(true),
	}

	maxAttempts := 5
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		log.Debugf("Polling attempt %d/%d", attempt, maxAttempts)

		reqCtx := ctx
		var cancel context.CancelFunc
		if reqCtx == nil {
			reqCtx = context.Background()
		}
		reqCtx, cancel = context.WithTimeout(reqCtx, 30*time.Second)

		bodyBytes, statusCode, errDo := o.executeStartupPOST(reqCtx, accessToken, "onboardUser", requestBody)
		cancel()
		if errDo != nil {
			return "", errDo
		}

		if statusCode == http.StatusOK {
			var data map[string]any
			if errDecode := json.Unmarshal(bodyBytes, &data); errDecode != nil {
				return "", fmt.Errorf("decode response: %w", errDecode)
			}

			if done, okDone := data["done"].(bool); okDone && done {
				projectID := ""
				if responseData, okResp := data["response"].(map[string]any); okResp {
					switch projectValue := responseData["cloudaicompanionProject"].(type) {
					case map[string]any:
						if id, okID := projectValue["id"].(string); okID {
							projectID = strings.TrimSpace(id)
						}
					case string:
						projectID = strings.TrimSpace(projectValue)
					}
				}

				if projectID != "" {
					log.Infof("Successfully fetched project_id: %s", projectID)
					return projectID, nil
				}

				preview := string(bodyBytes)
				if len(preview) > 500 {
					preview = preview[:500]
				}
				log.Warnf("onboardUser returned done=true but no project_id, response: %s", preview)
				return "", fmt.Errorf("no project_id in response")
			}

			time.Sleep(2 * time.Second)
			continue
		}

		responsePreview := strings.TrimSpace(string(bodyBytes))
		if len(responsePreview) > 500 {
			responsePreview = responsePreview[:500]
		}

		responseErr := responsePreview
		if len(responseErr) > 200 {
			responseErr = responseErr[:200]
		}
		return "", fmt.Errorf("http %d: %s", statusCode, responseErr)
	}

	return "", nil
}
