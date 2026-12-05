package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// flaky answers with status for the first failures requests, then succeeds.
func flaky(t *testing.T, status int, failures int64) (*Client, *atomic.Int64) {
	t.Helper()
	var calls atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) <= failures {
			w.WriteHeader(status)
			return
		}
		w.Write([]byte(`{"login":"ok"}`))
	}))
	t.Cleanup(srv.Close)
	return NewClient("t", WithBaseURL(srv.URL)), &calls
}

func TestRetriesTransientGatewayErrors(t *testing.T) {
	c, calls := flaky(t, http.StatusBadGateway, maxRetries)
	u, err := c.User(context.Background(), "x")
	if err != nil || u.Login != "ok" {
		t.Fatalf("User() = %+v, %v; want success after retries", u, err)
	}
	if got := calls.Load(); got != maxRetries+1 {
		t.Fatalf("calls = %d, want %d", got, maxRetries+1)
	}
}

func TestGivesUpAfterMaxRetries(t *testing.T) {
	c, calls := flaky(t, http.StatusServiceUnavailable, 100)
	if _, err := c.User(context.Background(), "x"); err == nil {
		t.Fatal("User() succeeded against a server that never recovers")
	}
	if got := calls.Load(); got != maxRetries+1 {
		t.Fatalf("calls = %d, want %d", got, maxRetries+1)
	}
}

func TestDoesNotRetryClientErrors(t *testing.T) {
	c, calls := flaky(t, http.StatusUnprocessableEntity, 1)
	if _, err := c.User(context.Background(), "x"); err == nil {
		t.Fatal("User() succeeded on a 422")
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("calls = %d, want 1", got)
	}
}
