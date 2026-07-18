package trafficengine

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestBlockClientBlockParsesConfirmedReceiptAndPayload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.URL.Path != PathBlockHost {
			t.Fatalf("path = %q, want %q", request.URL.Path, PathBlockHost)
		}
		var payload BlockHostRequest
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload.BlockType != "add" || len(payload.Data) != 1 || payload.Data[0].SID != 1100000023 {
			t.Fatalf("payload = %#v", payload)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"engineCode":200,"message":"blocked","receiptId":"receipt-23"}`))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL, server.Client())
	receipt, err := client.Block(context.Background(), "request-23", BlockHostCommand{
		SourceIP: 3221225985, SourcePort: 443, HostIPBlockType: "any", BlockDestinationRange: "any",
		DestinationPort: "0", SID: 1100000023, PolicyName: "manual response",
	})
	if err != nil {
		t.Fatalf("Block returned error: %v", err)
	}
	if receipt.Outcome != ReceiptApplied || receipt.EngineCode != 200 || receipt.Message != "blocked" || receipt.ReceiptID != "receipt-23" {
		t.Fatalf("receipt = %#v", receipt)
	}
}

func TestBlockClientUnblockUsesStoredSID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.URL.Path != PathUnblockHost {
			t.Fatalf("path = %q, want %q", request.URL.Path, PathUnblockHost)
		}
		var payload UnblockHostRequest
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if len(payload.IDs) != 1 || payload.IDs[0] != 1100000007 {
			t.Fatalf("payload = %#v", payload)
		}
		_, _ = w.Write([]byte(`{"success":true,"code":"200","message":"unblocked","data":{"receiptId":"receipt-7"}}`))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL, server.Client())
	receipt, err := client.Unblock(context.Background(), "request-7", 1100000007)
	if err != nil || receipt.Outcome != ReceiptApplied || receipt.ReceiptID != "receipt-7" {
		t.Fatalf("receipt = %#v, err = %v", receipt, err)
	}
}

func TestBlockClientBusinessRejectionIsFailedAndNotRetried(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		_, _ = w.Write([]byte(`{"success":false,"engineCode":422,"message":"policy rejected","receiptId":"reject-1"}`))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL, server.Client())
	receipt, err := client.Block(context.Background(), "request-1", BlockHostCommand{})
	if !errors.Is(err, ErrBusinessRejected) || receipt.Outcome != ReceiptFailed || receipt.EngineCode != 422 {
		t.Fatalf("receipt = %#v, err = %v", receipt, err)
	}
	if calls.Load() != 1 {
		t.Fatalf("calls = %d, want 1", calls.Load())
	}
}

func TestBlockClientTimeoutReturnsUnknownAtRetryBoundary(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		time.Sleep(80 * time.Millisecond)
		_, _ = w.Write([]byte(`{"success":true,"engineCode":200,"receiptId":"late"}`))
	}))
	defer server.Close()

	httpClient := server.Client()
	httpClient.Timeout = 10 * time.Millisecond
	client := newTestClient(t, server.URL, httpClient)
	receipt, err := client.Block(context.Background(), "request-1", BlockHostCommand{})
	if err == nil || receipt.Outcome != ReceiptUnknown {
		t.Fatalf("receipt = %#v, err = %v", receipt, err)
	}
	if calls.Load() != 3 {
		t.Fatalf("calls = %d, want 3", calls.Load())
	}
}

func TestBlockClientIncompleteResponseIsUnknown(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"code":200,"message":"accepted without receipt"}`))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL, server.Client())
	receipt, err := client.Block(context.Background(), "request-1", BlockHostCommand{})
	if err != nil || receipt.Outcome != ReceiptUnknown || receipt.EngineCode != 200 {
		t.Fatalf("receipt = %#v, err = %v", receipt, err)
	}
}

func TestBlockClientUnknownJSONIsUnknown(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"unexpected":{"status":"ok"}}`))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL, server.Client())
	receipt, err := client.Block(context.Background(), "request-1", BlockHostCommand{})
	if err != nil || receipt.Outcome != ReceiptUnknown {
		t.Fatalf("receipt = %#v, err = %v", receipt, err)
	}
}

func TestBlockClientRetriesTransientHTTPAndReturnsReceipt(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) < 3 {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"engineCode":200,"receiptId":"receipt-after-retry"}`))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL, server.Client())
	receipt, err := client.Block(context.Background(), "request-1", BlockHostCommand{})
	if err != nil || receipt.Outcome != ReceiptApplied || calls.Load() != 3 {
		t.Fatalf("receipt = %#v, calls = %d, err = %v", receipt, calls.Load(), err)
	}
}
