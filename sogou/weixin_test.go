package sogou_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/sogou-cli/sogou"
)

const weixinFixture = `<!DOCTYPE html><html><body>
<ul class="news-list">
  <li>
    <h3><a href="https://mp.weixin.qq.com/s/abc123">Go 并发编程实践</a></h3>
    <p class="txt-info">深入讲解 goroutine 与 channel 的协作模式...</p>
    <em class="account">GoCN社区</em>
    <span class="s-p">2天前</span>
  </li>
  <li>
    <h3><a href="https://mp.weixin.qq.com/s/def456">Go 泛型实战指南</a></h3>
    <p class="txt-info">Go 1.18 泛型特性全面解析...</p>
    <em class="account">Go语言中文网</em>
    <span class="s-p">昨天</span>
  </li>
</ul>
</body></html>`

func TestWeixin_Parse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(weixinFixture))
	}))
	defer srv.Close()

	cfg := sogou.DefaultConfig()
	cfg.Rate = 0
	cfg.Retries = 1
	c := sogou.NewClientWithConfig(cfg)

	articles, err := c.WeixinURL(context.Background(), srv.URL+"/weixin?type=2&query=golang&page=1", "golang")
	if err != nil {
		t.Fatalf("Weixin: %v", err)
	}
	if len(articles) != 2 {
		t.Fatalf("want 2 articles, got %d", len(articles))
	}
	if articles[0].Title != "Go 并发编程实践" {
		t.Errorf("articles[0].Title = %q, want %q", articles[0].Title, "Go 并发编程实践")
	}
	if articles[0].Account != "GoCN社区" {
		t.Errorf("articles[0].Account = %q, want %q", articles[0].Account, "GoCN社区")
	}
	if articles[0].URL != "https://mp.weixin.qq.com/s/abc123" {
		t.Errorf("articles[0].URL = %q", articles[0].URL)
	}
	if articles[0].PublishedAt == "" {
		t.Error("articles[0].PublishedAt is empty, want parsed date")
	}
}

func TestWeixin_PositionIncrement(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(weixinFixture))
	}))
	defer srv.Close()

	cfg := sogou.DefaultConfig()
	cfg.Rate = 0
	cfg.Retries = 1
	c := sogou.NewClientWithConfig(cfg)

	articles, err := c.WeixinURL(context.Background(), srv.URL+"/weixin", "test")
	if err != nil {
		t.Fatalf("Weixin: %v", err)
	}
	for i, a := range articles {
		if a.Position != i+1 {
			t.Errorf("articles[%d].Position = %d, want %d", i, a.Position, i+1)
		}
	}
}
