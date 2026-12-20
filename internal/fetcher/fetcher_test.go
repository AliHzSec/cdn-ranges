package fetcher

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestFetcherRetriesTransientStatusAndSetsUserAgent(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.UserAgent() != "test-agent" {
			t.Errorf("User-Agent = %q", request.UserAgent())
		}
		if attempts.Add(1) == 1 {
			response.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = response.Write([]byte("ok"))
	}))
	defer server.Close()

	client, err := New(Config{Timeout: time.Second, UserAgent: "test-agent", MaxRetries: 1, RetryDelay: time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	body, err := client.Fetch(context.Background(), server.URL)
	if err != nil || string(body) != "ok" {
		t.Fatalf("Fetch() = %q, %v", body, err)
	}
	if attempts.Load() != 2 {
		t.Fatalf("attempts = %d, want 2", attempts.Load())
	}
}

func TestFetcherFollowsRedirects(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/redirect" {
			http.Redirect(response, request, "/final", http.StatusFound)
			return
		}
		_, _ = response.Write([]byte("redirected"))
	}))
	defer server.Close()
	client, _ := New(Config{Timeout: time.Second, MaxRetries: 1})
	body, err := client.Fetch(context.Background(), server.URL+"/redirect")
	if err != nil || string(body) != "redirected" {
		t.Fatalf("Fetch() = %q, %v", body, err)
	}
}

func TestFetcherDoesNotRetryPermanentStatus(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		attempts.Add(1)
		response.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	client, _ := New(Config{Timeout: time.Second, MaxRetries: 2, RetryDelay: time.Millisecond})
	_, err := client.Fetch(context.Background(), server.URL)
	if err == nil || !strings.Contains(err.Error(), server.URL) || !strings.Contains(err.Error(), "404") {
		t.Fatalf("Fetch() error = %v", err)
	}
	if attempts.Load() != 1 {
		t.Fatalf("attempts = %d, want 1", attempts.Load())
	}
}

func TestFetcherHonorsCanceledContext(t *testing.T) {
	client, _ := New(Config{Timeout: time.Second, MaxRetries: 1})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := client.Fetch(ctx, "https://example.com/ips")
	if err == nil || !strings.Contains(err.Error(), "context canceled") || !strings.Contains(err.Error(), "https://example.com/ips") {
		t.Fatalf("Fetch() error = %v", err)
	}
}

func TestFetcherEnforcesBodyLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		_, _ = response.Write([]byte("12345"))
	}))
	defer server.Close()
	client, _ := New(Config{Timeout: time.Second, MaxRetries: 1, MaxBodyBytes: 4})
	_, err := client.Fetch(context.Background(), server.URL)
	if err == nil || !strings.Contains(err.Error(), "exceeds 4 bytes") {
		t.Fatalf("Fetch() error = %v", err)
	}
}

func TestFetcherRejectsInvalidURL(t *testing.T) {
	client, _ := New(Config{})
	for _, source := range []string{"ftp://example.com/ips", "://bad"} {
		_, err := client.Fetch(context.Background(), source)
		if err == nil || !strings.Contains(err.Error(), source) {
			t.Errorf("Fetch(%q) error = %v", source, err)
		}
	}
}

func TestNewRejectsInvalidConfiguration(t *testing.T) {
	if _, err := New(Config{Timeout: -time.Second}); err == nil {
		t.Fatal("New() accepted a negative timeout")
	}
	if _, err := New(Config{MaxBodyBytes: -1}); err == nil {
		t.Fatal("New() accepted a negative body limit")
	}
}

func TestFetcherNetworkErrorIncludesSource(t *testing.T) {
	client, _ := New(Config{Timeout: 50 * time.Millisecond, MaxRetries: 1, RetryDelay: time.Millisecond})
	source := "http://127.0.0.1:1/unreachable"
	_, err := client.Fetch(context.Background(), source)
	if err == nil || !strings.Contains(err.Error(), source) {
		t.Fatalf("Fetch() error = %v", err)
	}
}
