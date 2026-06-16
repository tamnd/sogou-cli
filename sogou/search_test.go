package sogou_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tamnd/sogou-cli/sogou"
)

const searchFixture = `<!DOCTYPE html><html><body>
<div class="results">
  <div class="rb" id="r_1">
    <h3 class="vr-title"><a href="https://www.sogou.com/link?url=golang.org">Go 语言官网</a></h3>
    <p class="str-info">Go 是 Google 开发的开源编程语言，旨在提高程序员的工作效率。</p>
    <div class="fb"><cite>golang.org</cite></div>
  </div>
  <div class="rb vr-result-gn" id="r_2">
    <h3 class="vr-title"><a href="https://www.sogou.com/link?url=ad.example.com">Go 培训班</a></h3>
    <em class="zan_text">商业推广</em>
    <p class="str-info">专业 Go 语言培训...</p>
    <div class="fb"><cite>ad.example.com</cite></div>
  </div>
</div>
</body></html>`

func newTestClient(t *testing.T, handler http.Handler) (*sogou.Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	cfg := sogou.DefaultConfig()
	cfg.Rate = 0 // no pacing in tests
	cfg.Retries = 1
	cfg.Timeout = 5 * time.Second
	c := sogou.NewClientWithConfig(cfg)
	return c, srv
}

func TestSearch_ParseResults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(searchFixture))
	}))
	defer srv.Close()

	cfg := sogou.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 1
	c := sogou.NewClientWithConfig(cfg)

	results, err := c.SearchURL(context.Background(), srv.URL+"/web?query=golang&page=1")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("want 2 results, got %d", len(results))
	}
	if results[0].Title != "Go 语言官网" {
		t.Errorf("result[0].Title = %q, want %q", results[0].Title, "Go 语言官网")
	}
	if results[0].IsAd {
		t.Error("result[0].IsAd = true, want false")
	}
	if !results[1].IsAd {
		t.Error("result[1].IsAd = false, want true (has zan_text + vr-result-gn class)")
	}
	if results[0].Position != 1 {
		t.Errorf("result[0].Position = %d, want 1", results[0].Position)
	}
}

func TestSearch_BlockedPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<html><body><div id="verify-box">请输入验证码</div></body></html>`))
	}))
	defer srv.Close()

	cfg := sogou.DefaultConfig()
	cfg.Rate = 0
	cfg.Retries = 1
	c := sogou.NewClientWithConfig(cfg)
	_, err := c.SearchURL(context.Background(), srv.URL+"/web?query=test&page=1")
	if err == nil {
		t.Fatal("expected blocked error, got nil")
	}
	code := sogou.ExitCode(err)
	if code != sogou.ExitBlocked {
		t.Errorf("exit code = %d, want %d (ExitBlocked)", code, sogou.ExitBlocked)
	}
}

func TestSearch_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
	}))
	defer srv.Close()

	cfg := sogou.DefaultConfig()
	cfg.Rate = 0
	cfg.Retries = 1
	c := sogou.NewClientWithConfig(cfg)
	_, err := c.SearchURL(context.Background(), srv.URL+"/web?query=test&page=1")
	if err == nil {
		t.Fatal("expected error for 500, got nil")
	}
}
