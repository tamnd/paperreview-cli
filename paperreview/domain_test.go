package paperreview

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tamnd/any-cli/kit"
)

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "paperreview" {
		t.Errorf("Scheme = %q, want paperreview", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "paperreview" {
		t.Errorf("Identity.Binary = %q, want paperreview", info.Identity.Binary)
	}
}

func TestDomainReviewHandler(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/token123") {
			t.Errorf("unexpected path %q, want suffix /token123", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{
			"token": "token123",
			"status": "completed",
			"title": "Test Paper",
			"summary": "A test summary.",
			"score": 8.5
		}`))
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	client := NewClient(cfg)

	in := reviewInput{Token: "token123", Client: client}
	var got []*ReviewResult
	err := reviewHandler(context.Background(), in, func(r *ReviewResult) error {
		got = append(got, r)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d records, want 1", len(got))
	}
	if got[0].Token != "token123" {
		t.Errorf("Token = %q, want token123", got[0].Token)
	}
	if got[0].Title != "Test Paper" {
		t.Errorf("Title = %q, want Test Paper", got[0].Title)
	}
	if got[0].Score != "8.5" {
		t.Errorf("Score = %q, want 8.5", got[0].Score)
	}
}

func TestDomainSubmitHandler(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.Method)
		}
		_, _ = w.Write([]byte(`{
			"token": "newtoken",
			"status": "pending",
			"message": "Submitted for review."
		}`))
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	client := NewClient(cfg)

	in := submitInput{URL: "https://arxiv.org/abs/1706.03762", Client: client}
	var got []*SubmitResult
	err := submitHandler(context.Background(), in, func(r *SubmitResult) error {
		got = append(got, r)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d records, want 1", len(got))
	}
	if got[0].Token != "newtoken" {
		t.Errorf("Token = %q, want newtoken", got[0].Token)
	}
	if got[0].Status != "pending" {
		t.Errorf("Status = %q, want pending", got[0].Status)
	}
}

func TestDomainReviewEmptyToken(t *testing.T) {
	in := reviewInput{Token: "", Client: nil}
	err := reviewHandler(context.Background(), in, func(r *ReviewResult) error { return nil })
	if err == nil {
		t.Error("expected error for empty token, got nil")
	}
}

func TestDomainSubmitEmptyURL(t *testing.T) {
	in := submitInput{URL: "", Client: nil}
	err := submitHandler(context.Background(), in, func(r *SubmitResult) error { return nil })
	if err == nil {
		t.Error("expected error for empty url, got nil")
	}
}

func TestHostWiring(t *testing.T) {
	h, err := kit.Open()
	if err != nil {
		t.Fatal(err)
	}
	// Verify the paperreview scheme is mounted.
	domains := h.Domains()
	found := false
	for _, d := range domains {
		if d == "paperreview" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("host domains = %v, want paperreview among them", domains)
	}
}
