package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

type memCache struct {
	mu      sync.Mutex
	entries map[string]struct {
		etag string
		body []byte
	}
}

func (m *memCache) Get(url string) (string, []byte, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.entries[url]
	return e.etag, e.body, ok, nil
}

func (m *memCache) Put(url, etag string, body []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.entries[url] = struct {
		etag string
		body []byte
	}{etag, body}
	return nil
}

func TestConditionalRequests(t *testing.T) {
	var mu sync.Mutex
	login, etag := "first", `"v1"`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", etag)
		w.Write([]byte(`{"login":"` + login + `"}`))
	}))
	defer srv.Close()

	c := NewClient("t", WithBaseURL(srv.URL), WithCache(&memCache{entries: map[string]struct {
		etag string
		body []byte
	}{}}))
	ctx := context.Background()
	user := func() string {
		t.Helper()
		u, err := c.User(ctx, "x")
		if err != nil {
			t.Fatal(err)
		}
		return u.Login
	}

	if got := user(); got != "first" {
		t.Fatalf("first fetch = %q", got)
	}
	// Unchanged: the 304 must be decoded from the cached body, not left empty.
	if got := user(); got != "first" {
		t.Fatalf("304 fetch = %q, want cached %q", got, "first")
	}
	if req, hits := c.Stats(); req != 2 || hits != 1 {
		t.Fatalf("Stats() = %d requests, %d hits; want 2, 1", req, hits)
	}

	// Changed upstream: the new body replaces the cached one.
	mu.Lock()
	login, etag = "second", `"v2"`
	mu.Unlock()
	if got := user(); got != "second" {
		t.Fatalf("changed fetch = %q", got)
	}
	if got := user(); got != "second" {
		t.Fatalf("304 after change = %q, want %q", got, "second")
	}
}
