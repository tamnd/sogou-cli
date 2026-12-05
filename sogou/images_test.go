package sogou_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/sogou-cli/sogou"
)

const imagesFixture = `<!DOCTYPE html><html><head></head><body>
<script>window.__INITIAL_STATE__ = {"data":{"items":[
  {"src_url":"https://img.example.com/gopher.jpg","thumb_url":"https://thumb.example.com/gopher.jpg","title":"Go Gopher 吉祥物","width":800,"height":600,"source_url":"https://blog.example.com/gopher"},
  {"src_url":"https://img.example.com/logo.png","thumb_url":"https://thumb.example.com/logo.png","title":"Go 语言 Logo","width":400,"height":400,"source_url":"https://golang.org"}
]}};</script>
</body></html>`

func TestImages_ParseJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(imagesFixture))
	}))
	defer srv.Close()

	cfg := sogou.DefaultConfig()
	cfg.Rate = 0
	cfg.Retries = 1
	c := sogou.NewClientWithConfig(cfg)

	results, err := c.ImagesURL(context.Background(), srv.URL+"/pics?query=gopher", "gopher")
	if err != nil {
		t.Fatalf("Images: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("want 2 images, got %d", len(results))
	}
	if results[0].SrcURL != "https://img.example.com/gopher.jpg" {
		t.Errorf("results[0].SrcURL = %q", results[0].SrcURL)
	}
	if results[0].Width != 800 {
		t.Errorf("results[0].Width = %d, want 800", results[0].Width)
	}
	if results[0].Title != "Go Gopher 吉祥物" {
		t.Errorf("results[0].Title = %q", results[0].Title)
	}
	if results[0].Position != 1 {
		t.Errorf("results[0].Position = %d, want 1", results[0].Position)
	}
}

func TestImages_FallbackHTML(t *testing.T) {
	fixture := `<!DOCTYPE html><html><body>
<div class="results-list">
  <li><img src="https://img.example.com/cat.jpg" alt="可爱的猫"><a href="https://cats.example.com/"></a></li>
</div>
</body></html>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(fixture))
	}))
	defer srv.Close()

	cfg := sogou.DefaultConfig()
	cfg.Rate = 0
	cfg.Retries = 1
	c := sogou.NewClientWithConfig(cfg)

	results, err := c.ImagesURL(context.Background(), srv.URL+"/pics?query=cat", "cat")
	if err != nil {
		t.Fatalf("Images: %v", err)
	}
	// At least one image parsed from HTML fallback
	if len(results) == 0 {
		t.Fatal("want at least 1 image from HTML fallback, got 0")
	}
}
