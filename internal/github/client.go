// Package github is a minimal GitHub REST client for the endpoints osc-radar reads.
package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"
)

const defaultBaseURL = "https://api.github.com"

// ResponseCache stores response bodies by URL with their ETags.
type ResponseCache interface {
	Get(url string) (etag string, body []byte, ok bool, err error)
	Put(url, etag string, body []byte) error
}

// Client calls the GitHub REST API.
type Client struct {
	baseURL string
	token   string
	http    *http.Client
	cache   ResponseCache

	requests  atomic.Int64
	cacheHits atomic.Int64
	// remaining is -1 until a response reports X-RateLimit-Remaining.
	remaining atomic.Int64
	resetUnix atomic.Int64
}

// Option configures a Client.
type Option func(*Client)

// WithCache makes the client send conditional requests for cached URLs.
// GitHub doesn't count an authenticated 304 against the rate limit.
func WithCache(c ResponseCache) Option { return func(cl *Client) { cl.cache = c } }

// WithBaseURL points the client at another API host, such as a test server.
func WithBaseURL(u string) Option { return func(cl *Client) { cl.baseURL = u } }

// NewClient returns a client authenticated with token. An empty token makes
// unauthenticated requests, which GitHub limits to 60 per hour.
func NewClient(token string, opts ...Option) *Client {
	c := &Client{
		baseURL: defaultBaseURL,
		token:   token,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
	c.remaining.Store(-1)
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Stats reports how many requests were made and how many of those GitHub
// answered with 304 Not Modified, served from the cache.
func (c *Client) Stats() (requests, cacheHits int64) {
	return c.requests.Load(), c.cacheHits.Load()
}

// RateLimit returns the remaining requests and reset time from the latest
// response. ok is false until a response has reported them.
func (c *Client) RateLimit() (remaining int64, reset time.Time, ok bool) {
	remaining = c.remaining.Load()
	if remaining < 0 {
		return 0, time.Time{}, false
	}
	return remaining, time.Unix(c.resetUnix.Load(), 0), true
}

// recordRateLimit keeps the lowest remaining count seen in the current
// window, since concurrent responses can arrive out of order.
func (c *Client) recordRateLimit(h http.Header) {
	remaining, err := strconv.ParseInt(h.Get("X-RateLimit-Remaining"), 10, 64)
	if err != nil {
		return
	}
	reset, _ := strconv.ParseInt(h.Get("X-RateLimit-Reset"), 10, 64)
	for {
		prevReset := c.resetUnix.Load()
		prev := c.remaining.Load()
		if reset == prevReset && prev >= 0 && remaining >= prev {
			return
		}
		if reset < prevReset {
			return // a straggler from an older window
		}
		if c.remaining.CompareAndSwap(prev, remaining) {
			c.resetUnix.Store(reset)
			return
		}
	}
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	// A cache read failure just means a full request.
	var cached []byte
	if c.cache != nil {
		if etag, body, ok, err := c.cache.Get(url); err == nil && ok {
			req.Header.Set("If-None-Match", etag)
			cached = body
		}
	}

	resp, err := c.do(ctx, req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	c.recordRateLimit(resp.Header)

	switch {
	case resp.StatusCode == http.StatusNotModified && cached != nil:
		c.cacheHits.Add(1)
		return json.Unmarshal(cached, out)
	case resp.StatusCode == http.StatusNotFound:
		return &NotFoundError{Path: path}
	case (resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests) &&
		resp.Header.Get("X-RateLimit-Remaining") == "0":
		reset, _ := strconv.ParseInt(resp.Header.Get("X-RateLimit-Reset"), 10, 64)
		return &RateLimitError{Reset: time.Unix(reset, 0)}
	case resp.StatusCode >= 300:
		var body struct {
			Message string `json:"message"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&body)
		return fmt.Errorf("github: GET %s: %s: %s", path, resp.Status, body.Message)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, out); err != nil {
		return err
	}
	// A failed cache write only costs a full request next time.
	if etag := resp.Header.Get("ETag"); c.cache != nil && etag != "" {
		_ = c.cache.Put(url, etag, body)
	}
	return nil
}

// maxRetries is how many times a request is repeated after a transient
// gateway error, which GitHub returns now and then under load.
const maxRetries = 2

// do sends req, retrying 502, 503 and 504 responses with a short backoff.
// The request has no body, so it can be resent as is.
func (c *Client) do(ctx context.Context, req *http.Request) (*http.Response, error) {
	for attempt := 0; ; attempt++ {
		c.requests.Add(1)
		resp, err := c.http.Do(req)
		if err != nil {
			return nil, err
		}
		switch resp.StatusCode {
		case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			if attempt < maxRetries {
				resp.Body.Close()
				select {
				case <-time.After(time.Duration(attempt+1) * 500 * time.Millisecond):
					continue
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			}
		}
		return resp, nil
	}
}
