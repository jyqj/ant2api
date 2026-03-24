package management

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"golang.org/x/net/proxy"
)

// proxyTestRequest is the request body for proxy testing.
type proxyTestRequest struct {
	ProxyURL string `json:"proxy_url"`
}

// proxyTestResponse is the response for proxy testing.
type proxyTestResponse struct {
	OK        bool   `json:"ok"`
	IP        string `json:"ip,omitempty"`
	LatencyMs int64  `json:"latency_ms,omitempty"`
	Error     string `json:"error,omitempty"`
}

// ipResponse is the JSON response from httpbin /ip endpoint.
type ipResponse struct {
	Origin string `json:"origin"`
}

// hostPortRegex matches ip:port or user:pass@ip:port without a scheme prefix.
var hostPortRegex = regexp.MustCompile(`^(?:[^@/:]+:[^@/:]+@)?[\w.\-\[\]:]+:\d+$`)

// NormalizeProxyURL converts a variety of proxy input formats into a
// well-formed URL string that Go's net/url can parse.
//
// Supported inputs:
//
//	socks5://1.2.3.4:1080          → as-is
//	http://1.2.3.4:8080            → as-is
//	https://1.2.3.4:8080           → as-is
//	1.2.3.4:1080                   → socks5://1.2.3.4:1080
//	user:pass@1.2.3.4:1080         → socks5://user:pass@1.2.3.4:1080
//	socks5://user:pass@1.2.3.4:1080→ as-is
func NormalizeProxyURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}

	// Already has a scheme – return as-is if valid.
	if strings.Contains(raw, "://") {
		if u, err := url.Parse(raw); err == nil && u.Scheme != "" && u.Host != "" {
			return raw
		}
	}

	// No scheme  — check for host:port or user:pass@host:port patterns.
	if hostPortRegex.MatchString(raw) {
		return "socks5://" + raw
	}

	// Fallback: return as-is and let the caller decide.
	return raw
}

// ProxyTest tests proxy connectivity by making a request through the proxy
// to httpbin.org/ip and returning the exit IP and latency.
//
// Endpoint:
//
//	POST /v0/management/proxy-test
//
// Request Body:
//
//	{"proxy_url": "socks5://1.2.3.4:1080"}
//
// Response:
//
//	{"ok": true, "ip": "1.2.3.4", "latency_ms": 123}
//	{"ok": false, "error": "connection refused"}
func (h *Handler) ProxyTest(c *gin.Context) {
	var req proxyTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, proxyTestResponse{OK: false, Error: "invalid request body"})
		return
	}

	normalized := NormalizeProxyURL(req.ProxyURL)
	if normalized == "" {
		c.JSON(http.StatusBadRequest, proxyTestResponse{OK: false, Error: "proxy_url is required"})
		return
	}

	transport := buildProxyTestTransport(normalized)
	if transport == nil {
		c.JSON(http.StatusBadRequest, proxyTestResponse{OK: false, Error: fmt.Sprintf("unsupported proxy format: %s", normalized)})
		return
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   8 * time.Second,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()

	start := time.Now()
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://httpbin.org/ip", nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, proxyTestResponse{OK: false, Error: err.Error()})
		return
	}
	httpReq.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := client.Do(httpReq)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		c.JSON(http.StatusOK, proxyTestResponse{OK: false, Error: err.Error()})
		return
	}
	defer func() {
		if errClose := resp.Body.Close(); errClose != nil {
			log.Debugf("proxy test: close body error: %v", errClose)
		}
	}()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
	if err != nil {
		c.JSON(http.StatusOK, proxyTestResponse{OK: false, Error: "failed to read response"})
		return
	}

	if resp.StatusCode != http.StatusOK {
		c.JSON(http.StatusOK, proxyTestResponse{OK: false, Error: fmt.Sprintf("httpbin returned status %d", resp.StatusCode)})
		return
	}

	var ipResp ipResponse
	if errJSON := json.Unmarshal(body, &ipResp); errJSON != nil {
		c.JSON(http.StatusOK, proxyTestResponse{OK: false, Error: "failed to parse httpbin response"})
		return
	}

	c.JSON(http.StatusOK, proxyTestResponse{
		OK:        true,
		IP:        strings.TrimSpace(ipResp.Origin),
		LatencyMs: latency,
	})
}

// buildProxyTestTransport creates an http.Transport configured to use the given proxy URL.
// It delegates to the same logic as buildProxyTransport but accepts the normalized URL.
func buildProxyTestTransport(proxyStr string) *http.Transport {
	proxyStr = strings.TrimSpace(proxyStr)
	if proxyStr == "" {
		return nil
	}

	proxyURL, errParse := url.Parse(proxyStr)
	if errParse != nil {
		log.WithError(errParse).Debug("proxy test: parse proxy URL failed")
		return nil
	}
	if proxyURL.Scheme == "" || proxyURL.Host == "" {
		log.Debug("proxy test: proxy URL missing scheme/host")
		return nil
	}

	if proxyURL.Scheme == "socks5" {
		var proxyAuth *proxy.Auth
		if proxyURL.User != nil {
			username := proxyURL.User.Username()
			password, _ := proxyURL.User.Password()
			proxyAuth = &proxy.Auth{User: username, Password: password}
		}
		dialer, errSOCKS5 := proxy.SOCKS5("tcp", proxyURL.Host, proxyAuth, proxy.Direct)
		if errSOCKS5 != nil {
			log.WithError(errSOCKS5).Debug("proxy test: create SOCKS5 dialer failed")
			return nil
		}
		return &http.Transport{
			Proxy: nil,
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				return dialer.Dial(network, addr)
			},
		}
	}

	if proxyURL.Scheme == "http" || proxyURL.Scheme == "https" {
		return &http.Transport{Proxy: http.ProxyURL(proxyURL)}
	}

	log.Debugf("proxy test: unsupported proxy scheme: %s", proxyURL.Scheme)
	return nil
}
