package trafficengine

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Autumn-27/ScopeSentry/internal/config"
)

func TestClientSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != PathRulesOpenSwitch {
			t.Fatalf("path = %q, want %q", r.URL.Path, PathRulesOpenSwitch)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"message":"ok"}`))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL, server.Client())
	result, err := client.Post(context.Background(), "request-1", PathRulesOpenSwitch, map[string]any{"key": "http", "value": 1})
	if err != nil {
		t.Fatalf("Post returned error: %v", err)
	}
	if result.Code != 200 || result.Message != "ok" {
		t.Fatalf("result = %#v", result)
	}
}

func TestClientBusinessRejectionIsNotRetried(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":422,"message":"rejected"}`))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL, server.Client())
	_, err := client.Post(context.Background(), "request-1", PathSuricataRule, nil)
	if !errors.Is(err, ErrBusinessRejected) {
		t.Fatalf("Post error = %v, want ErrBusinessRejected", err)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("calls = %d, want 1", got)
	}
}

func TestClientTimeoutIsRetriedAndReturned(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		time.Sleep(100 * time.Millisecond)
		_, _ = w.Write([]byte(`{"code":200}`))
	}))
	defer server.Close()

	httpClient := server.Client()
	httpClient.Timeout = 10 * time.Millisecond
	client := newTestClient(t, server.URL, httpClient)
	_, err := client.Post(context.Background(), "request-1", PathCustomRule, nil)
	if err == nil {
		t.Fatal("Post returned nil error")
	}
	if got := calls.Load(); got != 3 {
		t.Fatalf("calls = %d, want 3", got)
	}
}

func TestClientRetries502Twice(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		call := calls.Add(1)
		if call < 3 {
			http.Error(w, "unavailable", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":"200","message":"applied"}`))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL, server.Client())
	result, err := client.Post(context.Background(), "request-1", PathSnifferStatus, nil)
	if err != nil {
		t.Fatalf("Post returned error: %v", err)
	}
	if result.Code != 200 || calls.Load() != 3 {
		t.Fatalf("result = %#v, calls = %d", result, calls.Load())
	}
}

func TestClientDoesNotRetry400(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		http.Error(w, "bad request", http.StatusBadRequest)
	}))
	defer server.Close()

	client := newTestClient(t, server.URL, server.Client())
	_, err := client.Post(context.Background(), "request-1", PathAccusedSwitch, nil)
	if err == nil {
		t.Fatal("Post returned nil error")
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("calls = %d, want 1", got)
	}
}

func TestClientRejectsPathOutsideAllowlist(t *testing.T) {
	client := newTestClient(t, "http://127.0.0.1:8080", http.DefaultClient)
	_, err := client.Post(context.Background(), "request-1", "/admin/delete-all", nil)
	if !errors.Is(err, ErrPathNotAllowed) {
		t.Fatalf("Post error = %v, want ErrPathNotAllowed", err)
	}
}

func TestClientRejectsNonHTTPBaseURL(t *testing.T) {
	for _, baseURL := range []string{
		"file:///etc/passwd",
		"ftp://127.0.0.1/rpc",
		"//127.0.0.1/rpc",
		"http:///missing-host",
	} {
		_, err := NewClient(config.TrafficEngineConfig{BaseURL: baseURL})
		if !errors.Is(err, ErrInvalidBaseURL) {
			t.Fatalf("NewClient(%q) error = %v, want ErrInvalidBaseURL", baseURL, err)
		}
	}
}

func newTestClient(t *testing.T, baseURL string, httpClient *http.Client) *Client {
	t.Helper()
	client, err := NewClient(config.TrafficEngineConfig{BaseURL: baseURL}, WithHTTPClient(httpClient), WithRetryDelay(0))
	if err != nil {
		t.Fatalf("NewClient returned error: %v", err)
	}
	return client
}
