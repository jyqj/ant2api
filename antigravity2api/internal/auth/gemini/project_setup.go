package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/router-for-me/antigravity2api/internal/config"
	"github.com/router-for-me/antigravity2api/internal/misc"
	log "github.com/sirupsen/logrus"
	"github.com/tidwall/gjson"
	"golang.org/x/net/proxy"
	"golang.org/x/oauth2"
)

const (
	geminiCLIEndpoint = "https://cloudcode-pa.googleapis.com"
	geminiCLIVersion  = "v1internal"
)

type projectSelectionRequiredError struct{}

func (e *projectSelectionRequiredError) Error() string {
	return "gemini-cli project selection required"
}

func EnsureProjectAndOnboard(ctx context.Context, cfg *config.Config, proxyURL string, storage *GeminiTokenStorage, requestedProject string) error {
	if storage == nil {
		return fmt.Errorf("gemini-cli setup: token storage is nil")
	}
	httpClient, tokenMap, err := authenticatedGeminiHTTPClient(ctx, cfg, proxyURL, storage)
	if err != nil {
		return err
	}
	if tokenMap != nil {
		storage.Token = tokenMap
	}
	return performGeminiCLISetup(ctx, httpClient, storage, requestedProject)
}

func ApplyProjectSetupMetadata(ctx context.Context, cfg *config.Config, proxyURL string, metadata map[string]any, requestedProject string) (string, error) {
	if metadata == nil {
		return "", fmt.Errorf("gemini-cli setup: metadata is nil")
	}
	storage := storageFromMetadata(metadata)
	if strings.TrimSpace(storage.ProjectID) == "" {
		storage.ProjectID = strings.TrimSpace(requestedProject)
	}
	err := EnsureProjectAndOnboard(ctx, cfg, proxyURL, storage, requestedProject)
	metadata["type"] = "gemini-cli"
	if strings.TrimSpace(storage.Email) != "" {
		metadata["email"] = strings.TrimSpace(storage.Email)
	}
	if strings.TrimSpace(storage.ProjectID) != "" {
		metadata["project_id"] = strings.TrimSpace(storage.ProjectID)
	}
	if storage.Token != nil {
		metadata["token"] = storage.Token
		if tokenMap, ok := storage.Token.(map[string]any); ok {
			for _, key := range []string{"access_token", "refresh_token", "token_type", "expiry", "expires_in"} {
				if value, exists := tokenMap[key]; exists && value != nil {
					metadata[key] = value
				}
			}
		}
	}
	return strings.TrimSpace(storage.ProjectID), err
}

func performGeminiCLISetup(ctx context.Context, httpClient *http.Client, storage *GeminiTokenStorage, requestedProject string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if httpClient == nil {
		return fmt.Errorf("gemini-cli setup: http client is nil")
	}
	if storage == nil {
		return fmt.Errorf("gemini-cli setup: storage is nil")
	}

	metadata := map[string]string{
		"ideType":    "IDE_UNSPECIFIED",
		"platform":   "PLATFORM_UNSPECIFIED",
		"pluginType": "GEMINI",
	}
	trimmedRequest := strings.TrimSpace(requestedProject)
	explicitProject := trimmedRequest != ""

	loadReqBody := map[string]any{
		"metadata": metadata,
	}
	if explicitProject {
		loadReqBody["cloudaicompanionProject"] = trimmedRequest
	}

	var loadResp map[string]any
	if err := callGeminiCLI(ctx, httpClient, "loadCodeAssist", loadReqBody, &loadResp); err != nil {
		return fmt.Errorf("load code assist: %w", err)
	}

	tierID := "legacy-tier"
	if tiers, ok := loadResp["allowedTiers"].([]any); ok {
		for _, rawTier := range tiers {
			tier, okTier := rawTier.(map[string]any)
			if !okTier {
				continue
			}
			if isDefault, okDefault := tier["isDefault"].(bool); okDefault && isDefault {
				if id, okID := tier["id"].(string); okID && strings.TrimSpace(id) != "" {
					tierID = strings.TrimSpace(id)
					break
				}
			}
		}
	}

	projectID := trimmedRequest
	if projectID == "" {
		projectID = parseGeminiProjectValue(loadResp["cloudaicompanionProject"])
	}
	if projectID == "" {
		autoOnboardReq := map[string]any{
			"tierId":   tierID,
			"metadata": metadata,
		}
		autoCtx, autoCancel := context.WithTimeout(ctx, 30*time.Second)
		defer autoCancel()
		for attempt := 1; ; attempt++ {
			var onboardResp map[string]any
			if err := callGeminiCLI(autoCtx, httpClient, "onboardUser", autoOnboardReq, &onboardResp); err != nil {
				return fmt.Errorf("auto-discovery onboardUser: %w", err)
			}
			if done, _ := onboardResp["done"].(bool); done {
				if resp, ok := onboardResp["response"].(map[string]any); ok {
					projectID = parseGeminiProjectValue(resp["cloudaicompanionProject"])
				}
				break
			}
			log.Debugf("gemini-cli setup: onboarding in progress, attempt %d", attempt)
			select {
			case <-autoCtx.Done():
				return &projectSelectionRequiredError{}
			case <-time.After(2 * time.Second):
			}
		}
		if projectID == "" {
			return &projectSelectionRequiredError{}
		}
		log.Infof("gemini-cli setup: auto-discovered project ID %s", projectID)
	}

	onboardReqBody := map[string]any{
		"tierId":                  tierID,
		"metadata":                metadata,
		"cloudaicompanionProject": projectID,
	}
	storage.ProjectID = projectID

	for {
		var onboardResp map[string]any
		if err := callGeminiCLI(ctx, httpClient, "onboardUser", onboardReqBody, &onboardResp); err != nil {
			return fmt.Errorf("onboard user: %w", err)
		}
		if done, _ := onboardResp["done"].(bool); done {
			responseProjectID := ""
			if resp, ok := onboardResp["response"].(map[string]any); ok {
				responseProjectID = parseGeminiProjectValue(resp["cloudaicompanionProject"])
			}

			finalProjectID := projectID
			if responseProjectID != "" {
				if explicitProject && !strings.EqualFold(responseProjectID, projectID) {
					isFreeUser := strings.HasPrefix(projectID, "gen-lang-client-") ||
						strings.EqualFold(tierID, "FREE") ||
						strings.EqualFold(tierID, "LEGACY") ||
						strings.Contains(strings.ToLower(projectID), "gen-lang-client")
					if isFreeUser {
						log.Infof("gemini-cli setup: frontend project %s maps to backend project %s; using backend project", projectID, responseProjectID)
						finalProjectID = responseProjectID
					} else {
						log.Warnf("gemini-cli setup: onboarding returned project %s instead of requested %s; keeping requested project", responseProjectID, projectID)
					}
				} else {
					finalProjectID = responseProjectID
				}
			}
			storage.ProjectID = strings.TrimSpace(finalProjectID)
			if storage.ProjectID == "" {
				storage.ProjectID = strings.TrimSpace(projectID)
			}
			if storage.ProjectID == "" {
				return fmt.Errorf("onboard user completed without project id")
			}
			log.Infof("gemini-cli setup: onboarding complete with project %s", storage.ProjectID)
			return nil
		}
		time.Sleep(5 * time.Second)
	}
}

func callGeminiCLI(ctx context.Context, httpClient *http.Client, endpoint string, body any, result any) error {
	url := fmt.Sprintf("%s/%s:%s", geminiCLIEndpoint, geminiCLIVersion, endpoint)
	if strings.HasPrefix(endpoint, "operations/") {
		url = fmt.Sprintf("%s/%s", geminiCLIEndpoint, endpoint)
	}

	var reader io.Reader
	if body != nil {
		rawBody, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
		reader = bytes.NewReader(rawBody)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, reader)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", misc.GeminiCLIUserAgent(""))
	req.Header.Set("X-Goog-Api-Client", misc.GeminiCLIApiClientHeader)

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer func() {
		if errClose := resp.Body.Close(); errClose != nil {
			log.Errorf("response body close error: %v", errClose)
		}
	}()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("api request failed with status %d: %s", resp.StatusCode, strings.TrimSpace(string(bodyBytes)))
	}
	if result == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	if err = json.NewDecoder(resp.Body).Decode(result); err != nil {
		return fmt.Errorf("decode response body: %w", err)
	}
	return nil
}

func authenticatedGeminiHTTPClient(ctx context.Context, cfg *config.Config, proxyURL string, storage *GeminiTokenStorage) (*http.Client, map[string]any, error) {
	if storage == nil {
		return nil, nil, fmt.Errorf("gemini-cli setup: missing token storage")
	}
	tokenMap := tokenMapFromStorage(storage)
	if len(tokenMap) == 0 {
		return nil, nil, fmt.Errorf("gemini-cli setup: missing oauth token")
	}

	var token oauth2.Token
	raw, _ := json.Marshal(tokenMap)
	if err := json.Unmarshal(raw, &token); err != nil {
		return nil, nil, fmt.Errorf("gemini-cli setup: parse token: %w", err)
	}
	if strings.TrimSpace(token.AccessToken) == "" {
		return nil, nil, fmt.Errorf("gemini-cli setup: access token missing")
	}

	ctxToken := ctx
	if ctxToken == nil {
		ctxToken = context.Background()
	}
	if proxyHTTPClient := geminiProxyHTTPClient(cfg, proxyURL); proxyHTTPClient != nil {
		ctxToken = context.WithValue(ctxToken, oauth2.HTTPClient, proxyHTTPClient)
	}
	conf := OAuthConfig("")
	source := conf.TokenSource(ctxToken, &token)
	currentToken, err := source.Token()
	if err != nil {
		return nil, nil, fmt.Errorf("gemini-cli setup: refresh token: %w", err)
	}
	updatedMap := tokenMapFromOAuthToken(currentToken)
	return conf.Client(ctxToken, currentToken), updatedMap, nil
}

func tokenMapFromStorage(storage *GeminiTokenStorage) map[string]any {
	if storage == nil {
		return nil
	}
	if tokenMap, ok := storage.Token.(map[string]any); ok && len(tokenMap) > 0 {
		return cloneProjectSetupMap(tokenMap)
	}
	return nil
}

func tokenMapFromOAuthToken(tok *oauth2.Token) map[string]any {
	if tok == nil {
		return nil
	}
	raw, err := json.Marshal(tok)
	if err != nil {
		return nil
	}
	var tokenMap map[string]any
	if err = json.Unmarshal(raw, &tokenMap); err != nil {
		return nil
	}
	tokenMap["token_uri"] = "https://oauth2.googleapis.com/token"
	tokenMap["client_id"] = ClientID
	tokenMap["client_secret"] = ClientSecret
	tokenMap["scopes"] = Scopes
	tokenMap["universe_domain"] = "googleapis.com"
	return tokenMap
}

func storageFromMetadata(metadata map[string]any) *GeminiTokenStorage {
	if metadata == nil {
		return &GeminiTokenStorage{}
	}
	storage := &GeminiTokenStorage{
		ProjectID: metadataString(metadata["project_id"]),
		Email:     metadataString(metadata["email"]),
		Type:      "gemini-cli",
	}
	if tokenMap, ok := metadata["token"].(map[string]any); ok && len(tokenMap) > 0 {
		storage.Token = cloneProjectSetupMap(tokenMap)
		return storage
	}
	tokenMap := make(map[string]any)
	for _, key := range []string{"access_token", "refresh_token", "token_type", "expiry", "expires_in"} {
		if value, exists := metadata[key]; exists && value != nil {
			tokenMap[key] = value
		}
	}
	if len(tokenMap) > 0 {
		storage.Token = tokenMap
	}
	return storage
}

func geminiProxyHTTPClient(cfg *config.Config, explicitProxyURL string) *http.Client {
	proxyURL := strings.TrimSpace(explicitProxyURL)
	if proxyURL == "" && cfg != nil {
		proxyURL = strings.TrimSpace(cfg.ProxyURL)
	}
	if proxyURL == "" {
		return nil
	}
	parsedURL, err := url.Parse(proxyURL)
	if err != nil {
		return nil
	}

	var transport *http.Transport
	switch parsedURL.Scheme {
	case "socks5":
		var proxyAuth *proxy.Auth
		if parsedURL.User != nil {
			username := parsedURL.User.Username()
			password, _ := parsedURL.User.Password()
			proxyAuth = &proxy.Auth{User: username, Password: password}
		}
		dialer, err := proxy.SOCKS5("tcp", parsedURL.Host, proxyAuth, proxy.Direct)
		if err != nil {
			return nil
		}
		transport = &http.Transport{
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				return dialer.Dial(network, addr)
			},
		}
	case "http", "https":
		transport = &http.Transport{Proxy: http.ProxyURL(parsedURL)}
	default:
		return nil
	}
	return &http.Client{Transport: transport}
}

func parseGeminiProjectValue(raw any) string {
	switch typed := raw.(type) {
	case string:
		return strings.TrimSpace(typed)
	case map[string]any:
		if id, ok := typed["id"].(string); ok {
			return strings.TrimSpace(id)
		}
		return strings.TrimSpace(gjson.GetBytes(mustMarshal(typed), "id").String())
	default:
		return ""
	}
}

func metadataString(raw any) string {
	switch typed := raw.(type) {
	case string:
		return strings.TrimSpace(typed)
	case fmt.Stringer:
		return strings.TrimSpace(typed.String())
	default:
		return strings.TrimSpace(fmt.Sprint(raw))
	}
}

func cloneProjectSetupMap(in map[string]any) map[string]any {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func mustMarshal(v any) []byte {
	raw, _ := json.Marshal(v)
	return raw
}
