package sogou_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tamnd/sogou-cli/sogou"
)

const suggestFixture = `{"query":"go lang","sugs":[{"q":"go language","type":0},{"q":"go golang tutorial","type":0},{"q":"go 面试题","type":1}]}`

func TestSuggest_Parse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(suggestFixture))
	}))
	defer srv.Close()

	cfg := sogou.DefaultConfig()
	cfg.Rate = 0
	cfg.Retries = 1
	cfg.Timeout = 5 * time.Second
	c := sogou.NewClientWithConfig(cfg)

	sugs, err := c.SuggestURL(context.Background(), srv.URL+"/suggest", "go lang", 0)
	if err != nil {
		t.Fatalf("Suggest: %v", err)
	}
	if len(sugs) != 3 {
		t.Fatalf("want 3 suggestions, got %d", len(sugs))
	}
	if sugs[0].Text != "go language" {
		t.Errorf("sugs[0].Text = %q, want %q", sugs[0].Text, "go language")
	}
	if sugs[2].SugType != 1 {
		t.Errorf("sugs[2].SugType = %d, want 1", sugs[2].SugType)
	}
}

func TestSuggest_Limit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(suggestFixture))
	}))
	defer srv.Close()

	cfg := sogou.DefaultConfig()
	cfg.Rate = 0
	cfg.Retries = 1
	c := sogou.NewClientWithConfig(cfg)

	sugs, err := c.SuggestURL(context.Background(), srv.URL+"/suggest", "go lang", 2)
	if err != nil {
		t.Fatalf("Suggest: %v", err)
	}
	if len(sugs) != 2 {
		t.Fatalf("want 2 suggestions (limited), got %d", len(sugs))
	}
}

func TestSuggest_EmptyBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"query":"x","sugs":[]}`))
	}))
	defer srv.Close()

	cfg := sogou.DefaultConfig()
	cfg.Rate = 0
	cfg.Retries = 1
	c := sogou.NewClientWithConfig(cfg)

	sugs, err := c.SuggestURL(context.Background(), srv.URL+"/suggest", "x", 0)
	if err != nil {
		t.Fatalf("Suggest: %v", err)
	}
	if len(sugs) != 0 {
		t.Errorf("want 0 suggestions, got %d", len(sugs))
	}
}
