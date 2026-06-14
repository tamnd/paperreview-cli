package paperreview

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const mockReviewResponse = `{
  "token": "abc123",
  "status": "completed",
  "title": "Attention Is All You Need",
  "summary": "This paper introduces the Transformer architecture based solely on attention mechanisms.",
  "score": 9.2,
  "review": "This landmark paper proposes a novel architecture dispensing with recurrence and convolutions."
}`

const mockSubmitResponse = `{
  "token": "abc123",
  "status": "pending",
  "message": "Paper submitted for review."
}`

func newTestClient(ts *httptest.Server) *Client {
	cfg := DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return NewClient(cfg)
}

func TestReviewFetchesByToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/abc123") {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		_, _ = w.Write([]byte(mockReviewResponse))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	r, err := c.Review(context.Background(), "abc123")
	if err != nil {
		t.Fatal(err)
	}
	if r.Token != "abc123" {
		t.Errorf("token = %q, want abc123", r.Token)
	}
	if r.Status != "completed" {
		t.Errorf("status = %q, want completed", r.Status)
	}
	if r.Title != "Attention Is All You Need" {
		t.Errorf("title = %q", r.Title)
	}
	if r.Summary == "" {
		t.Error("summary is empty")
	}
	if r.Review == "" {
		t.Error("review is empty")
	}
}

func TestReviewSendsUserAgent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte(mockReviewResponse))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.Review(context.Background(), "abc123")
	if err != nil {
		t.Fatal(err)
	}
}

func TestSubmitPostsJSON(t *testing.T) {
	var gotContentType string
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.Method)
		}
		gotContentType = r.Header.Get("Content-Type")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		_, _ = w.Write([]byte(mockSubmitResponse))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.Submit(context.Background(), "https://arxiv.org/abs/1706.03762")
	if err != nil {
		t.Fatal(err)
	}
	if gotContentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", gotContentType)
	}
	var payload map[string]string
	if err := json.Unmarshal([]byte(gotBody), &payload); err != nil {
		t.Fatalf("body is not valid JSON: %v", err)
	}
	if payload["paper_url"] != "https://arxiv.org/abs/1706.03762" {
		t.Errorf("paper_url = %q", payload["paper_url"])
	}
}

func TestSubmitParsesResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(mockSubmitResponse))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	r, err := c.Submit(context.Background(), "https://arxiv.org/abs/1706.03762")
	if err != nil {
		t.Fatal(err)
	}
	if r.Token != "abc123" {
		t.Errorf("token = %q, want abc123", r.Token)
	}
	if r.Status != "pending" {
		t.Errorf("status = %q, want pending", r.Status)
	}
	if r.Message == "" {
		t.Error("message is empty")
	}
}

func TestRetriesOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(mockReviewResponse))
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := NewClient(cfg)

	start := time.Now()
	_, err := c.Review(context.Background(), "abc123")
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

func TestNon200Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.Review(context.Background(), "notexist")
	if err == nil {
		t.Fatal("expected error for 404, got nil")
	}
}
