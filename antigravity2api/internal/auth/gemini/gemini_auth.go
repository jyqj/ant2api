package gemini

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/router-for-me/antigravity2api/internal/browser"
	"github.com/router-for-me/antigravity2api/internal/config"
	"github.com/router-for-me/antigravity2api/internal/misc"
	"github.com/router-for-me/antigravity2api/internal/util"
	log "github.com/sirupsen/logrus"
	"github.com/tidwall/gjson"
	"golang.org/x/net/proxy"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	ClientID            = "REDACTED_GOOGLE_CLIENT_ID_GEMINI"
	ClientSecret        = "REDACTED_GOOGLE_CLIENT_SECRET_GEMINI"
	DefaultCallbackPort = 8085
)

var Scopes = []string{
	"https://www.googleapis.com/auth/cloud-platform",
	"https://www.googleapis.com/auth/userinfo.email",
	"https://www.googleapis.com/auth/userinfo.profile",
}

type GeminiAuth struct{}

type WebLoginOptions struct {
	NoBrowser    bool
	CallbackPort int
	Prompt       func(string) (string, error)
}

func NewGeminiAuth() *GeminiAuth { return &GeminiAuth{} }

func OAuthConfig(redirectURI string) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     ClientID,
		ClientSecret: ClientSecret,
		RedirectURL:  strings.TrimSpace(redirectURI),
		Scopes:       Scopes,
		Endpoint:     google.Endpoint,
	}
}

func (g *GeminiAuth) GetAuthenticatedClient(ctx context.Context, ts *GeminiTokenStorage, cfg *config.Config, opts *WebLoginOptions) (*http.Client, error) {
	callbackPort := DefaultCallbackPort
	if opts != nil && opts.CallbackPort > 0 {
		callbackPort = opts.CallbackPort
	}
	callbackURL := fmt.Sprintf("http://localhost:%d/oauth2callback", callbackPort)

	if cfg != nil {
		if parsedProxy, err := url.Parse(strings.TrimSpace(cfg.ProxyURL)); err == nil && parsedProxy != nil && parsedProxy.Scheme != "" {
			var transport *http.Transport
			if parsedProxy.Scheme == "socks5" {
				username := parsedProxy.User.Username()
				password, _ := parsedProxy.User.Password()
				auth := &proxy.Auth{User: username, Password: password}
				dialer, errSOCKS := proxy.SOCKS5("tcp", parsedProxy.Host, auth, proxy.Direct)
				if errSOCKS != nil {
					return nil, fmt.Errorf("create SOCKS5 dialer failed: %w", errSOCKS)
				}
				transport = &http.Transport{
					DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
						return dialer.Dial(network, addr)
					},
				}
			} else if parsedProxy.Scheme == "http" || parsedProxy.Scheme == "https" {
				transport = &http.Transport{Proxy: http.ProxyURL(parsedProxy)}
			}
			if transport != nil {
				ctx = context.WithValue(ctx, oauth2.HTTPClient, &http.Client{Transport: transport})
			}
		}
	}

	conf := OAuthConfig(callbackURL)

	var token *oauth2.Token
	if ts.Token == nil {
		fmt.Println("Could not load Gemini CLI token from file, starting OAuth flow.")
		var err error
		token, err = g.getTokenFromWeb(ctx, conf, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to get token from web: %w", err)
		}
		newStorage, err := g.createTokenStorage(ctx, conf, token, ts.ProjectID)
		if err != nil {
			return nil, err
		}
		*ts = *newStorage
	}

	tokenJSON, _ := json.Marshal(ts.Token)
	if err := json.Unmarshal(tokenJSON, &token); err != nil {
		return nil, fmt.Errorf("failed to unmarshal token: %w", err)
	}

	return conf.Client(ctx, token), nil
}

func (g *GeminiAuth) createTokenStorage(ctx context.Context, conf *oauth2.Config, token *oauth2.Token, projectID string) (*GeminiTokenStorage, error) {
	httpClient := conf.Client(ctx, token)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.googleapis.com/oauth2/v1/userinfo?alt=json", nil)
	if err != nil {
		return nil, fmt.Errorf("could not get user info: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer func() {
		if errClose := resp.Body.Close(); errClose != nil {
			log.Errorf("failed to close response body: %v", errClose)
		}
	}()
	bodyBytes, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("get user info request failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}
	email := gjson.GetBytes(bodyBytes, "email").String()
	var tokenMap map[string]any
	jsonData, _ := json.Marshal(token)
	if err = json.Unmarshal(jsonData, &tokenMap); err != nil {
		return nil, fmt.Errorf("failed to unmarshal token: %w", err)
	}
	tokenMap["token_uri"] = "https://oauth2.googleapis.com/token"
	tokenMap["client_id"] = ClientID
	tokenMap["client_secret"] = ClientSecret
	tokenMap["scopes"] = Scopes
	tokenMap["universe_domain"] = "googleapis.com"
	return &GeminiTokenStorage{
		Token:     tokenMap,
		ProjectID: strings.TrimSpace(projectID),
		Email:     strings.TrimSpace(email),
		Type:      "gemini-cli",
	}, nil
}

func (g *GeminiAuth) CreateTokenStorage(ctx context.Context, token *oauth2.Token, projectID string) (*GeminiTokenStorage, error) {
	conf := OAuthConfig("")
	return g.createTokenStorage(ctx, conf, token, projectID)
}

func (g *GeminiAuth) getTokenFromWeb(ctx context.Context, conf *oauth2.Config, opts *WebLoginOptions) (*oauth2.Token, error) {
	callbackPort := DefaultCallbackPort
	if opts != nil && opts.CallbackPort > 0 {
		callbackPort = opts.CallbackPort
	}
	callbackURL := fmt.Sprintf("http://localhost:%d/oauth2callback", callbackPort)
	codeChan := make(chan string, 1)
	errChan := make(chan error, 1)

	mux := http.NewServeMux()
	server := &http.Server{Addr: fmt.Sprintf(":%d", callbackPort), Handler: mux}
	conf.RedirectURL = callbackURL

	mux.HandleFunc("/oauth2callback", func(w http.ResponseWriter, r *http.Request) {
		if errValue := r.URL.Query().Get("error"); errValue != "" {
			_, _ = fmt.Fprintf(w, "Authentication failed: %s", errValue)
			select {
			case errChan <- fmt.Errorf("authentication failed via callback: %s", errValue):
			default:
			}
			return
		}
		code := strings.TrimSpace(r.URL.Query().Get("code"))
		if code == "" {
			_, _ = fmt.Fprint(w, "Authentication failed: code not found.")
			select {
			case errChan <- fmt.Errorf("code not found in callback"):
			default:
			}
			return
		}
		_, _ = fmt.Fprint(w, "<html><body><h1>Authentication successful!</h1><p>You can close this window.</p></body></html>")
		select {
		case codeChan <- code:
		default:
		}
	})

	go func() {
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			select {
			case errChan <- err:
			default:
			}
		}
	}()

	authURL := conf.AuthCodeURL("state-token", oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("prompt", "consent"))
	noBrowser := opts != nil && opts.NoBrowser
	if !noBrowser {
		fmt.Println("Opening browser for Gemini CLI authentication...")
		if !browser.IsAvailable() {
			util.PrintSSHTunnelInstructions(callbackPort)
			fmt.Printf("Please manually open this URL in your browser:\n\n%s\n", authURL)
		} else if err := browser.OpenURL(authURL); err != nil {
			log.Warnf("Failed to open browser automatically: %v", err)
			util.PrintSSHTunnelInstructions(callbackPort)
			fmt.Printf("Please manually open this URL in your browser:\n\n%s\n", authURL)
		}
	} else {
		util.PrintSSHTunnelInstructions(callbackPort)
		fmt.Printf("Please open this URL in your browser:\n\n%s\n", authURL)
	}

	fmt.Println("Waiting for Gemini CLI authentication callback...")
	timeout := time.NewTimer(5 * time.Minute)
	defer timeout.Stop()
	var promptTimer *time.Timer
	var promptC <-chan time.Time
	if opts != nil && opts.Prompt != nil {
		promptTimer = time.NewTimer(15 * time.Second)
		promptC = promptTimer.C
		defer promptTimer.Stop()
	}

	var authCode string
waitLoop:
	for {
		select {
		case code := <-codeChan:
			authCode = code
			break waitLoop
		case err := <-errChan:
			return nil, err
		case <-promptC:
			promptC = nil
			if promptTimer != nil {
				promptTimer.Stop()
			}
			select {
			case code := <-codeChan:
				authCode = code
				break waitLoop
			case err := <-errChan:
				return nil, err
			default:
			}
			input, err := opts.Prompt("Paste the Gemini callback URL (or press Enter to keep waiting): ")
			if err != nil {
				return nil, err
			}
			parsed, err := misc.ParseOAuthCallback(input)
			if err != nil {
				return nil, err
			}
			if parsed == nil {
				continue
			}
			if parsed.Error != "" {
				return nil, fmt.Errorf("authentication failed via callback: %s", parsed.Error)
			}
			if parsed.Code == "" {
				return nil, fmt.Errorf("code not found in callback")
			}
			authCode = parsed.Code
			break waitLoop
		case <-timeout.C:
			return nil, fmt.Errorf("oauth flow timed out")
		}
	}

	if err := server.Shutdown(ctx); err != nil {
		log.Errorf("failed to shut down callback server: %v", err)
	}
	token, err := conf.Exchange(ctx, authCode)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange token: %w", err)
	}
	fmt.Println("Gemini CLI authentication successful.")
	return token, nil
}
