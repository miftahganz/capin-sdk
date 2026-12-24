package capin

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func testClient(t *testing.T, url string, opts ...Option) *Client {
	t.Helper()
	opts = append([]Option{WithBaseURL(url), WithRetryDelay(time.Millisecond)}, opts...)
	client, err := New("test-key", opts...)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestHealth(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/health" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("x-api-key"); got != "test-key" {
			t.Errorf("x-api-key = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"status":"ok"}`))
	}))
	defer server.Close()

	result, err := testClient(t, server.URL).Health(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if result.Success == nil || !*result.Success || result.Get("status") != "ok" {
		t.Fatalf("unexpected result %+v raw %v", result, result.Raw)
	}
}

func TestTurnstileHeaderAndBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/turnstile" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("x-api-key"); got != "test-key" {
			t.Errorf("x-api-key = %q", got)
		}
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		if body["sitekey"] != "0xabc" || body["siteurl"] != "https://example.com" {
			t.Errorf("unexpected body %v", body)
		}
		if _, ok := body["action"]; ok {
			t.Errorf("empty action must be omitted, body %v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"token":"tok-123"}`))
	}))
	defer server.Close()

	result, err := testClient(t, server.URL).Turnstile(context.Background(), TurnstileParams{
		Sitekey: "0xabc",
		Siteurl: "https://example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Token != "tok-123" {
		t.Fatalf("token = %q", result.Token)
	}
}

func TestCreditErrorIsTyped(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		_, _ = w.Write([]byte(`{"success":false,"error":"insufficient credit","code":"NO_CREDIT"}`))
	}))
	defer server.Close()

	_, err := testClient(t, server.URL).Turnstile(context.Background(), TurnstileParams{Sitekey: "0xabc"})
	if err == nil {
		t.Fatal("expected error")
	}
	var capinErr *Error
	if !errors.As(err, &capinErr) {
		t.Fatalf("error is %T, want *Error", err)
	}
	if capinErr.Kind != KindCredit || capinErr.Status != 402 || capinErr.Code != "NO_CREDIT" || capinErr.Retryable {
		t.Fatalf("unexpected error %+v", capinErr)
	}
	if !errors.Is(err, ErrCredit) {
		t.Fatalf("errors.Is(err, ErrCredit) = false for %v", err)
	}
}

func TestSuccessFalseOn200IsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":false,"error":"solve failed"}`))
	}))
	defer server.Close()

	_, err := testClient(t, server.URL).Health(context.Background())
	var capinErr *Error
	if !errors.As(err, &capinErr) || capinErr.Status != 200 {
		t.Fatalf("err = %v, want *Error with status 200", err)
	}
}

func TestGetRetriesOn503(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if calls.Add(1) < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"success":false,"error":"busy"}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"status":"ok"}`))
	}))
	defer server.Close()

	result, err := testClient(t, server.URL).Health(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if result.Get("status") != "ok" || calls.Load() != 3 {
		t.Fatalf("status = %v, calls = %d", result.Get("status"), calls.Load())
	}
}

func TestPostDoesNotRetryByDefault(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"success":false,"error":"busy"}`))
	}))
	defer server.Close()

	_, err := testClient(t, server.URL).Turnstile(context.Background(), TurnstileParams{Sitekey: "0xabc"})
	if err == nil {
		t.Fatal("expected error")
	}
	if calls.Load() != 1 {
		t.Fatalf("calls = %d, want 1", calls.Load())
	}
}

func TestNewRequiresAPIKey(t *testing.T) {
	if _, err := New(""); err == nil {
		t.Fatal("expected error for empty api key")
	}
}
