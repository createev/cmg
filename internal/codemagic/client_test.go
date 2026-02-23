package codemagic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"
)

func TestClientDoRetriesAndSetsAuthHeader(t *testing.T) {
	var calls int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("x-auth-token"); got != "tok_123" {
			t.Fatalf("expected x-auth-token header, got %q", got)
		}

		count := atomic.AddInt32(&calls, 1)
		if count == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"message":"temporary"}`))
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "tok_123", WithMaxRetries(2), WithBackoff(1*time.Millisecond))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	var out map[string]bool
	if err := client.Do(context.Background(), Request{Path: "/test"}, &out); err != nil {
		t.Fatalf("Do() error = %v", err)
	}

	if !out["ok"] {
		t.Fatalf("expected out.ok=true, got %#v", out)
	}
	if atomic.LoadInt32(&calls) != 2 {
		t.Fatalf("expected 2 calls, got %d", calls)
	}
}

func TestClientDoReturnsTypedNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"detail":"not found"}`))
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "", WithMaxRetries(0))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	err = client.Do(context.Background(), Request{Path: "/missing"}, nil)
	if err == nil {
		t.Fatal("expected error")
	}

	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if !apiErr.IsNotFound() {
		t.Fatalf("expected IsNotFound=true, got false")
	}
	if apiErr.Message != "not found" {
		t.Fatalf("expected message 'not found', got %q", apiErr.Message)
	}
}

func TestPaginationApply(t *testing.T) {
	q := (Pagination{Page: 0, PageSize: 1000}).Apply(nil)
	if q.Get("page") != "1" {
		t.Fatalf("expected page=1, got %q", q.Get("page"))
	}
	if q.Get("page_size") != "100" {
		t.Fatalf("expected page_size=100, got %q", q.Get("page_size"))
	}
}

func TestParseAPIErrorFallsBackToMessage(t *testing.T) {
	body, _ := json.Marshal(map[string]string{"message": "bad request"})
	err := parseAPIError(http.StatusBadRequest, body)
	if err.Message != "bad request" {
		t.Fatalf("expected message fallback, got %q", err.Message)
	}
}

func TestResolveURLJoinsPathAndQuery(t *testing.T) {
	client, err := NewClient("https://codemagic.io", "")
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	u, err := client.resolveURL("/api/v3/user/apps", url.Values{"page": []string{"2"}})
	if err != nil {
		t.Fatalf("resolveURL() error = %v", err)
	}

	if got := u.String(); got != "https://codemagic.io/api/v3/user/apps?page=2" {
		t.Fatalf("unexpected URL: %s", got)
	}
}
