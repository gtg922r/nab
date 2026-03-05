package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultBaseURL is the base URL of the YNAB API.
	DefaultBaseURL = "https://api.ynab.com/v1"

	// Version is the current version of the nab CLI.
	Version = "0.1.0"

	// userAgent is sent with every request.
	userAgent = "nab/" + Version + " (github.com/pyronic/nab)"

	// rateLimit is the YNAB API rate limit (requests per hour).
	rateLimit = 200

	// rateLimitWarningThreshold triggers a warning when approaching the limit.
	rateLimitWarningThreshold = 180
)

// APIError is returned when the YNAB API responds with an error status.
type APIError struct {
	Response   ErrorDetail
	StatusCode int
}

func (e *APIError) Error() string {
	if e.Response.Detail != "" {
		return fmt.Sprintf("ynab api error %d (%s): %s", e.StatusCode, e.Response.Name, e.Response.Detail)
	}
	return fmt.Sprintf("ynab api error %d (%s): %s", e.StatusCode, e.Response.ID, e.Response.Name)
}

// Client is an HTTP client for the YNAB API.
type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
	budget     string

	// Rate-limit tracking.
	mu           sync.Mutex
	requestTimes []time.Time
}

// ClientOption configures a Client.
type ClientOption func(*Client)

// WithBaseURL overrides the default API base URL.
func WithBaseURL(u string) ClientOption {
	return func(c *Client) { c.baseURL = strings.TrimRight(u, "/") }
}

// WithHTTPClient overrides the default http.Client.
func WithHTTPClient(hc *http.Client) ClientOption {
	return func(c *Client) { c.httpClient = hc }
}

// WithBudget sets the default budget ID used by budgetPath.
func WithBudget(id string) ClientOption {
	return func(c *Client) { c.budget = id }
}

// NewClient creates a new YNAB API client.
func NewClient(token string, opts ...ClientOption) *Client {
	c := &Client{
		baseURL:    DefaultBaseURL,
		token:      token,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		budget:     "last-used",
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// Budget returns the currently configured budget ID.
func (c *Client) Budget() string { return c.budget }

// budgetPath returns "/budgets/{id}/seg1/seg2/...".
func (c *Client) budgetPath(segments ...string) string {
	parts := []string{"/budgets", c.budget}
	parts = append(parts, segments...)
	return strings.Join(parts, "/")
}

// ---------------------------------------------------------------------------
// Core HTTP helpers
// ---------------------------------------------------------------------------

func (c *Client) get(ctx context.Context, path string, params url.Values, result interface{}) error {
	return c.do(ctx, http.MethodGet, path, nil, params, result)
}

func (c *Client) post(ctx context.Context, path string, body interface{}, result interface{}) error {
	return c.do(ctx, http.MethodPost, path, body, nil, result)
}

func (c *Client) put(ctx context.Context, path string, body interface{}, result interface{}) error {
	return c.do(ctx, http.MethodPut, path, body, nil, result)
}

func (c *Client) patch(ctx context.Context, path string, body interface{}, result interface{}) error {
	return c.do(ctx, http.MethodPatch, path, body, nil, result)
}

func (c *Client) delete(ctx context.Context, path string, result interface{}) error {
	return c.do(ctx, http.MethodDelete, path, nil, nil, result)
}

func (c *Client) do(ctx context.Context, method, path string, body interface{}, params url.Values, result interface{}) error {
	// Build URL.
	u := c.baseURL + path
	if len(params) > 0 {
		u += "?" + params.Encode()
	}

	// Encode body.
	var bodyReader io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(buf)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, bodyReader)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("User-Agent", userAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	// Rate-limit bookkeeping.
	c.trackRequest()

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("http request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		var errResp ErrorResponse
		if jsonErr := json.Unmarshal(respBody, &errResp); jsonErr == nil && errResp.Error.ID != "" {
			return &APIError{Response: errResp.Error, StatusCode: resp.StatusCode}
		}
		return &APIError{
			Response:   ErrorDetail{ID: fmt.Sprintf("%d", resp.StatusCode), Name: http.StatusText(resp.StatusCode)},
			StatusCode: resp.StatusCode,
		}
	}

	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

// trackRequest records a request timestamp and warns when the hourly rate
// limit is being approached.
func (c *Client) trackRequest() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-1 * time.Hour)

	// Prune old entries.
	var recent []time.Time
	for _, t := range c.requestTimes {
		if t.After(cutoff) {
			recent = append(recent, t)
		}
	}
	recent = append(recent, now)
	c.requestTimes = recent

	if len(recent) >= rateLimitWarningThreshold {
		log.Printf("warning: %d/%d YNAB API requests used in the last hour", len(recent), rateLimit)
	}
}
