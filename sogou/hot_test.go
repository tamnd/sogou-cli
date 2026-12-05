package sogou_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/sogou-cli/sogou"
)

const hotFixture = `<!DOCTYPE html><html><body>
<div class="hot-words-list">
  <ul>
    <li><span class="num">1</span><a>2026年世界杯</a><span class="label">热</span></li>
    <li><span class="num">2</span><a>台风天气</a></li>
    <li><span class="num">3</span><a>高考录取结果</a><span class="label">新</span></li>
  </ul>
</div>
</body></html>`

func TestHot_Parse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(hotFixture))
	}))
	defer srv.Close()

	cfg := sogou.DefaultConfig()
	cfg.Rate = 0
	cfg.Retries = 1
	c := sogou.NewClientWithConfig(cfg)

	items, err := c.HotURL(context.Background(), srv.URL+"/", 0)
	if err != nil {
		t.Fatalf("Hot: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("want 3 items, got %d", len(items))
	}
	if items[0].Term != "2026年世界杯" {
		t.Errorf("items[0].Term = %q, want %q", items[0].Term, "2026年世界杯")
	}
	if items[0].Rank != 1 {
		t.Errorf("items[0].Rank = %d, want 1", items[0].Rank)
	}
}

func TestHot_Limit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(hotFixture))
	}))
	defer srv.Close()

	cfg := sogou.DefaultConfig()
	cfg.Rate = 0
	cfg.Retries = 1
	c := sogou.NewClientWithConfig(cfg)

	items, err := c.HotURL(context.Background(), srv.URL+"/", 2)
	if err != nil {
		t.Fatalf("Hot: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("want 2 items (limited), got %d", len(items))
	}
}
