package trafficengine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/config"
)

const (
	PathRulesOpenSwitch = "/api/rules_open/switch"
	PathSnifferStatus   = "/api/sniffer/status"
	PathAccusedSwitch   = "/api/self_response/accused_switch"
	PathSuricataRule    = "/api/suricata/rule"
	PathCustomRule      = "/api/custom/rule"

	connectTimeout = 3 * time.Second
	requestTimeout = 10 * time.Second
	maxRetries     = 2
	maxBodyBytes   = 1 << 20
)

var (
	ErrInvalidBaseURL   = errors.New("traffic engine base URL must be an absolute HTTP(S) URL")
	ErrPathNotAllowed   = errors.New("traffic engine RPC path is not allowed")
	ErrBusinessRejected = errors.New("traffic engine rejected the request")
	ErrInvalidResponse  = errors.New("traffic engine returned an invalid response")
)

var allowedPaths = map[string]struct{}{
	PathRulesOpenSwitch: {},
	PathSnifferStatus:   {},
	PathAccusedSwitch:   {},
	PathSuricataRule:    {},
	PathCustomRule:      {},
}

// HTTPStatusError reports an HTTP rejection without exposing its response body.
type HTTPStatusError struct {
	StatusCode int
}

func (err *HTTPStatusError) Error() string {
	return fmt.Sprintf("traffic engine returned HTTP status %d", err.StatusCode)
}

// Client calls only the traffic engine endpoints compiled into allowedPaths.
type Client struct {
	baseURL    string
	httpClient *http.Client
	retryDelay time.Duration
	logger     *slog.Logger
}

// Option customizes testable transport concerns without weakening path validation.
type Option func(*Client)

// WithHTTPClient injects a transport, primarily for deterministic tests.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(client *Client) {
		if httpClient != nil {
			client.httpClient = httpClient
		}
	}
}

// WithRetryDelay changes the delay between retryable attempts.
func WithRetryDelay(delay time.Duration) Option {
	return func(client *Client) {
		client.retryDelay = delay
	}
}

// NewClient validates the configured base URL before any request can be sent.
func NewClient(cfg config.TrafficEngineConfig, options ...Option) (*Client, error) {
	parsed, err := url.Parse(strings.TrimSpace(cfg.BaseURL))
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.User != nil {
		return nil, ErrInvalidBaseURL
	}

	dialer := &net.Dialer{Timeout: connectTimeout}
	client := &Client{
		baseURL: strings.TrimRight(parsed.String(), "/"),
		httpClient: &http.Client{
			Transport: &http.Transport{DialContext: dialer.DialContext},
			Timeout:   requestTimeout,
		},
		retryDelay: 100 * time.Millisecond,
		logger:     slog.Default(),
	}
	for _, option := range options {
		option(client)
	}
	return client, nil
}

// Post sends JSON to one fixed, allowlisted traffic engine path.
func (client *Client) Post(ctx context.Context, requestID, path string, payload any) (Result, error) {
	if _, ok := allowedPaths[path]; !ok {
		return Result{}, ErrPathNotAllowed
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return Result{}, fmt.Errorf("encode traffic engine request: %w", err)
	}

	for attempt := 0; attempt <= maxRetries; attempt++ {
		result, retry, callErr := client.postOnce(ctx, requestID, path, body)
		if !retry || attempt == maxRetries {
			return result, callErr
		}
		if err := waitForRetry(ctx, client.retryDelay); err != nil {
			return Result{}, err
		}
	}
	return Result{}, errors.New("traffic engine retry loop exhausted")
}

func (client *Client) postOnce(ctx context.Context, requestID, path string, body []byte) (Result, bool, error) {
	startedAt := time.Now()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, client.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return Result{}, false, fmt.Errorf("create traffic engine request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Request-ID", requestID)

	response, err := client.httpClient.Do(request)
	if err != nil {
		client.log(requestID, path, 0, startedAt)
		return Result{}, ctx.Err() == nil, fmt.Errorf("call traffic engine: %w", err)
	}
	defer response.Body.Close()
	client.log(requestID, path, response.StatusCode, startedAt)

	if retryableStatus(response.StatusCode) {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, maxBodyBytes))
		return Result{HTTPStatus: response.StatusCode}, true, &HTTPStatusError{StatusCode: response.StatusCode}
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return Result{HTTPStatus: response.StatusCode}, false, &HTTPStatusError{StatusCode: response.StatusCode}
	}

	data, err := io.ReadAll(io.LimitReader(response.Body, maxBodyBytes+1))
	if err != nil || len(data) > maxBodyBytes {
		return Result{HTTPStatus: response.StatusCode}, false, ErrInvalidResponse
	}
	result, err := decodeResult(data, response.StatusCode)
	if err != nil {
		return Result{HTTPStatus: response.StatusCode}, false, err
	}
	if result.Code != http.StatusOK {
		return result, false, fmt.Errorf("%w: code %d", ErrBusinessRejected, result.Code)
	}
	return result, false, nil
}

func decodeResult(data []byte, statusCode int) (Result, error) {
	var envelope struct {
		Code    json.RawMessage `json:"code"`
		Message string          `json:"message"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil || len(envelope.Code) == 0 {
		return Result{}, ErrInvalidResponse
	}

	var code int
	if err := json.Unmarshal(envelope.Code, &code); err != nil {
		var text string
		if err := json.Unmarshal(envelope.Code, &text); err != nil {
			return Result{}, ErrInvalidResponse
		}
		parsed, err := strconv.Atoi(text)
		if err != nil {
			return Result{}, ErrInvalidResponse
		}
		code = parsed
	}
	return Result{Code: code, Message: envelope.Message, HTTPStatus: statusCode}, nil
}

func retryableStatus(statusCode int) bool {
	return statusCode == http.StatusBadGateway || statusCode == http.StatusServiceUnavailable || statusCode == http.StatusGatewayTimeout
}

func waitForRetry(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return nil
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (client *Client) log(requestID, path string, statusCode int, startedAt time.Time) {
	client.logger.Info("traffic engine RPC",
		"requestId", requestID,
		"path", path,
		"statusCode", statusCode,
		"duration", time.Since(startedAt),
	)
}
