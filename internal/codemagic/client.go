package codemagic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"
)

const (
	defaultTimeout    = 30 * time.Second
	defaultMaxRetries = 2
	defaultBackoff    = 300 * time.Millisecond
)

type Client struct {
	baseURL    *url.URL
	token      string
	httpClient *http.Client
	maxRetries int
	backoff    time.Duration
}

type Option func(*Client)

func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) {
		c.httpClient = client
	}
}

func WithMaxRetries(maxRetries int) Option {
	return func(c *Client) {
		c.maxRetries = maxRetries
	}
}

func WithBackoff(backoff time.Duration) Option {
	return func(c *Client) {
		c.backoff = backoff
	}
}

func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) {
		if c.httpClient == nil {
			c.httpClient = &http.Client{}
		}
		c.httpClient.Timeout = timeout
	}
}

func NewClient(baseURL, token string, opts ...Option) (*Client, error) {
	if strings.TrimSpace(baseURL) == "" {
		return nil, errors.New("base URL is required")
	}

	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse base URL: %w", err)
	}

	c := &Client{
		baseURL:    u,
		token:      token,
		httpClient: &http.Client{Timeout: defaultTimeout},
		maxRetries: defaultMaxRetries,
		backoff:    defaultBackoff,
	}

	for _, opt := range opts {
		opt(c)
	}

	if c.maxRetries < 0 {
		c.maxRetries = 0
	}
	if c.backoff < 0 {
		c.backoff = 0
	}
	if c.httpClient == nil {
		c.httpClient = &http.Client{Timeout: defaultTimeout}
	}
	if c.httpClient.Timeout == 0 {
		c.httpClient.Timeout = defaultTimeout
	}

	return c, nil
}

type Request struct {
	Method string
	Path   string
	Query  url.Values
	Body   any
}

type APIError struct {
	StatusCode int
	Message    string
	Body       string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("codemagic API error: status=%d message=%s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("codemagic API error: status=%d", e.StatusCode)
}

func (e *APIError) IsAuthError() bool {
	return e.StatusCode == http.StatusUnauthorized || e.StatusCode == http.StatusForbidden
}

func (e *APIError) IsNotFound() bool {
	return e.StatusCode == http.StatusNotFound
}

func (c *Client) Do(ctx context.Context, req Request, out any) error {
	if req.Method == "" {
		req.Method = http.MethodGet
	}

	endpoint, err := c.resolveURL(req.Path, req.Query)
	if err != nil {
		return err
	}

	var bodyBytes []byte
	if req.Body != nil {
		bodyBytes, err = json.Marshal(req.Body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
	}

	attempts := c.maxRetries + 1
	var lastErr error

	for attempt := 0; attempt < attempts; attempt++ {
		httpReq, err := http.NewRequestWithContext(ctx, req.Method, endpoint.String(), bytes.NewReader(bodyBytes))
		if err != nil {
			return fmt.Errorf("build request: %w", err)
		}

		httpReq.Header.Set("Accept", "application/json")
		if req.Body != nil {
			httpReq.Header.Set("Content-Type", "application/json")
		}
		if c.token != "" {
			httpReq.Header.Set("x-auth-token", c.token)
		}

		resp, err := c.httpClient.Do(httpReq)
		if err != nil {
			if shouldRetryNetError(err) && attempt < attempts-1 {
				time.Sleep(c.backoffForAttempt(attempt))
				continue
			}
			return fmt.Errorf("request failed: %w", err)
		}

		body, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr != nil {
			return fmt.Errorf("read response body: %w", readErr)
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if out == nil || len(body) == 0 {
				return nil
			}
			if err := json.Unmarshal(body, out); err != nil {
				return fmt.Errorf("decode response: %w", err)
			}
			return nil
		}

		apiErr := parseAPIError(resp.StatusCode, body)
		lastErr = apiErr

		if shouldRetryStatus(resp.StatusCode) && attempt < attempts-1 {
			time.Sleep(c.retryDelay(resp.Header, attempt))
			continue
		}

		return apiErr
	}

	if lastErr != nil {
		return lastErr
	}
	return errors.New("request failed with no error detail")
}

func (c *Client) resolveURL(p string, query url.Values) (*url.URL, error) {
	u := *c.baseURL
	u.Path = path.Join(c.baseURL.Path, p)
	u.RawQuery = query.Encode()
	return &u, nil
}

func (c *Client) retryDelay(headers http.Header, attempt int) time.Duration {
	if reset := headers.Get("ratelimit-reset"); reset != "" {
		if seconds, err := strconv.Atoi(reset); err == nil && seconds > 0 {
			resetDelay := time.Duration(seconds) * time.Second
			if resetDelay <= 30*time.Second {
				return resetDelay
			}
		}
	}
	return c.backoffForAttempt(attempt)
}

func (c *Client) backoffForAttempt(attempt int) time.Duration {
	if c.backoff == 0 {
		return 0
	}
	factor := math.Pow(2, float64(attempt))
	return time.Duration(float64(c.backoff) * factor)
}

func parseAPIError(statusCode int, body []byte) *APIError {
	errObj := &APIError{StatusCode: statusCode, Body: string(body)}

	var payload struct {
		Detail  string `json:"detail"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &payload); err == nil {
		errObj.Message = firstNonEmpty(payload.Detail, payload.Message)
	}

	return errObj
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func shouldRetryStatus(statusCode int) bool {
	switch statusCode {
	case http.StatusTooManyRequests, http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

func shouldRetryNetError(err error) bool {
	var netErr net.Error
	return errors.As(err, &netErr)
}

type Pagination struct {
	Page     int
	PageSize int
}

func (p Pagination) Normalize() Pagination {
	n := p
	if n.Page <= 0 {
		n.Page = 1
	}
	if n.PageSize <= 0 {
		n.PageSize = 30
	}
	if n.PageSize > 100 {
		n.PageSize = 100
	}
	return n
}

func (p Pagination) Apply(query url.Values) url.Values {
	n := p.Normalize()
	if query == nil {
		query = url.Values{}
	}
	query.Set("page", strconv.Itoa(n.Page))
	query.Set("page_size", strconv.Itoa(n.PageSize))
	return query
}
