package executor

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"

	"github.com/router-for-me/antigravity2api/internal/config"
	log "github.com/sirupsen/logrus"
)

func newAntigravityRequest(
	ctx context.Context,
	method string,
	requestURL string,
	body []byte,
	token string,
	userAgent string,
	projectID string,
	host string,
	headerSetter func(*http.Request, string),
) (*http.Request, error) {
	var bodyReader io.Reader
	chunkedBody := body != nil && strings.Contains(requestURL, antigravityStreamPath)
	if body != nil {
		if chunkedBody {
			bodyReader = io.NopCloser(bytes.NewReader(body))
		} else {
			bodyReader = bytes.NewReader(body)
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, requestURL, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if userAgent != "" {
		req.Header.Set("User-Agent", userAgent)
	}
	if headerSetter != nil {
		headerSetter(req, projectID)
	}
	if host != "" {
		req.Host = host
	}
	if chunkedBody {
		req.ContentLength = -1
		req.TransferEncoding = []string{"chunked"}
	}
	return req, nil
}

func executeAntigravityRequest(
	ctx context.Context,
	cfg *config.Config,
	httpClient *http.Client,
	req *http.Request,
	requestBody []byte,
) (int, []byte, error) {
	recordAPIRequest(ctx, cfg, upstreamRequestLog{
		URL:      req.URL.String(),
		Method:   req.Method,
		Headers:  req.Header.Clone(),
		Body:     bytes.Clone(requestBody),
		Provider: antigravityAuthType,
	})

	resp, err := httpClient.Do(req)
	if err != nil {
		recordAPIResponseError(ctx, cfg, err)
		return 0, nil, err
	}
	defer func() {
		if errClose := resp.Body.Close(); errClose != nil {
			log.Errorf("antigravity request: close response body error: %v", errClose)
		}
	}()

	recordAPIResponseMetadata(ctx, cfg, resp.StatusCode, resp.Header.Clone())

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		recordAPIResponseError(ctx, cfg, err)
		return resp.StatusCode, nil, err
	}
	appendAPIResponseChunk(ctx, cfg, bodyBytes)
	return resp.StatusCode, bodyBytes, nil
}
