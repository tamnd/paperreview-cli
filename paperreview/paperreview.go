// Package paperreview is the library behind the paperreview command line:
// the HTTP client, request shaping, and the typed data models for paperreview.ai.
//
// The client talks to the public paperreview.ai REST API. No authentication
// is required. It sets a real User-Agent, paces requests, and retries transient
// 429/5xx errors with exponential backoff.
package paperreview

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// DefaultUserAgent identifies the client to paperreview.ai.
const DefaultUserAgent = "paperreview/dev (+https://github.com/tamnd/paperreview-cli)"

// Config holds constructor parameters.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://api.paperreview.ai",
		UserAgent: DefaultUserAgent,
		Rate:      500 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
	}
}

// Client talks to the paperreview.ai API.
type Client struct {
	cfg        Config
	httpClient *http.Client
	mu         sync.Mutex
	last       time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: cfg.Timeout},
	}
}

// Review fetches a paper review by token.
// It calls GET {BaseURL}/api/review/{token}.
func (c *Client) Review(ctx context.Context, token string) (*ReviewResult, error) {
	url := fmt.Sprintf("%s/api/review/%s", c.cfg.BaseURL, token)
	b, err := c.get(ctx, url)
	if err != nil {
		return nil, err
	}
	// Use an intermediate struct because the API may return score as a number.
	var raw struct {
		Token   string `json:"token"`
		Status  string `json:"status"`
		Title   string `json:"title"`
		Summary string `json:"summary"`
		Score   any    `json:"score"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("decode review: %w", err)
	}
	score := ""
	switch v := raw.Score.(type) {
	case string:
		score = v
	case float64:
		score = fmt.Sprintf("%g", v)
	}
	return &ReviewResult{
		Token:   raw.Token,
		Status:  raw.Status,
		Title:   raw.Title,
		Summary: raw.Summary,
		Score:   score,
	}, nil
}

// Submit submits a paper URL for AI review.
// It calls POST {BaseURL}/api/review with {"paper_url": paperURL}.
func (c *Client) Submit(ctx context.Context, paperURL string) (*SubmitResult, error) {
	url := fmt.Sprintf("%s/api/review", c.cfg.BaseURL)
	payload := struct {
		PaperURL string `json:"paper_url"`
	}{PaperURL: paperURL}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}
	b, err := c.post(ctx, url, body)
	if err != nil {
		return nil, err
	}
	var r SubmitResult
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, fmt.Errorf("decode submit: %w", err)
	}
	return &r, nil
}

// get performs a GET request with retries.
func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		b, retry, err := c.doGet(ctx, url)
		if err == nil {
			return b, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

// post performs a POST request with retries.
func (c *Client) post(ctx context.Context, url string, body []byte) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		b, retry, err := c.doPost(ctx, url, body)
		if err == nil {
			return b, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("post %s: %w", url, lastErr)
}

func (c *Client) doGet(ctx context.Context, url string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Accept", "application/json")
	return c.execute(req)
}

func (c *Client) doPost(ctx context.Context, url string, body []byte) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	return c.execute(req)
}

func (c *Client) execute(req *http.Request) ([]byte, bool, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}
