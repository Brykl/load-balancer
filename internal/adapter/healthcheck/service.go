// Package healthcheck implements a health check adapter for verifying backend availability.
package healthcheck

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

const defaultTimeout = 5 * time.Second

// Checker checks backend availability over HTTP.
type Checker struct {
	client *http.Client
}

// NewChecker creates a new Checker with the given HTTP request timeout.
// If timeout is not positive, a default timeout of 5s is used.
func NewChecker(timeout time.Duration) *Checker {
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	return &Checker{
		client: &http.Client{Timeout: timeout},
	}
}

// CheckBackend sends an HTTP GET request to the backend URL and reports whether it responds with a 2xx status.
func (c *Checker) CheckBackend(ctx context.Context, target url.URL) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return false
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return false
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	return resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices
}
