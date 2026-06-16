package sogou

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// Search fetches one page of Sogou web search results for query.
func (c *Client) Search(ctx context.Context, query string, page int) ([]SearchResult, error) {
	if page < 1 {
		page = 1
	}
	base := c.cfg.BaseURL
	if base == "" {
		base = WebBaseURL
	}
	u := fmt.Sprintf("%s/web?query=%s&page=%d", base, encodeQuery(query), page)
	return c.SearchURL(ctx, u)
}

// SearchURL fetches a SERP page at an arbitrary URL (used by tests with httptest).
func (c *Client) SearchURL(ctx context.Context, u string) ([]SearchResult, error) {
	doc, err := c.GetHTML(ctx, u)
	if err != nil {
		return nil, err
	}
	q := ""
	return parseSearchResults(doc, q), nil
}

// Suggest fetches autocomplete suggestions for prefix from the Sogou suggest API.
func (c *Client) Suggest(ctx context.Context, prefix string, limit int) ([]Suggestion, error) {
	u := fmt.Sprintf("%s?type=web&query=%s&enc=utf8", SugURL, encodeQuery(prefix))
	return c.SuggestURL(ctx, u, prefix, limit)
}

// SuggestURL fetches suggestions from an arbitrary URL (used by tests with httptest).
func (c *Client) SuggestURL(ctx context.Context, u, prefix string, limit int) ([]Suggestion, error) {
	body, err := c.GetJSON(ctx, u)
	if err != nil {
		return nil, err
	}
	return parseSuggestions(body, prefix, limit), nil
}

// Hot fetches trending search terms from the Sogou hot-search page.
func (c *Client) Hot(ctx context.Context, limit int) ([]HotItem, error) {
	return c.HotURL(ctx, TopBaseURL+"/", limit)
}

// HotURL fetches hot items from an arbitrary URL (used by tests with httptest).
func (c *Client) HotURL(ctx context.Context, u string, limit int) ([]HotItem, error) {
	doc, err := c.GetHTML(ctx, u)
	if err != nil {
		return nil, err
	}
	items := parseHotItems(doc)
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	return items, nil
}

// Weixin fetches one page of WeChat public-account article search results.
func (c *Client) Weixin(ctx context.Context, query string, page int) ([]WeixinArticle, error) {
	if page < 1 {
		page = 1
	}
	u := fmt.Sprintf("%s/weixin?type=2&query=%s&page=%d", WeixinBaseURL, encodeQuery(query), page)
	return c.WeixinURL(ctx, u, query)
}

// WeixinURL fetches WeChat articles from an arbitrary URL (used by tests).
func (c *Client) WeixinURL(ctx context.Context, u, query string) ([]WeixinArticle, error) {
	doc, err := c.GetHTML(ctx, u)
	if err != nil {
		return nil, err
	}
	return parseWeixinArticles(doc, query), nil
}

// Images fetches one page of Sogou image search results for query.
func (c *Client) Images(ctx context.Context, query string, start, size int) ([]ImageResult, error) {
	if size <= 0 {
		size = 48
	}
	u := fmt.Sprintf("%s/pics?query=%s&start=%d&pagesize=%d", PicBaseURL, encodeQuery(query), start, size)
	return c.ImagesURL(ctx, u, query)
}

// ImagesURL fetches image results from an arbitrary URL (used by tests).
func (c *Client) ImagesURL(ctx context.Context, u, query string) ([]ImageResult, error) {
	body, err := c.Get(ctx, u)
	if err != nil {
		return nil, err
	}
	return parseImageResults(body, query), nil
}

// --- parsers ---

func parseSearchResults(doc *goquery.Document, query string) []SearchResult {
	now := time.Now().UTC().Format(time.RFC3339)
	var results []SearchResult
	pos := 0
	doc.Find("div.rb").Each(func(_ int, s *goquery.Selection) {
		pos++
		title := strings.TrimSpace(s.Find("h3").Text())
		if title == "" {
			return
		}
		href, _ := s.Find("h3 a").Attr("href")
		finalURL := DecodeSogouURL(href)
		snippet := strings.TrimSpace(s.Find("p.str-info, p.str_info").Text())
		site := strings.TrimSpace(s.Find("cite").Text())
		isAd := s.HasClass("vr-result-gn") || s.Find("em.zan_text").Length() > 0
		results = append(results, SearchResult{
			Query:     query,
			Position:  pos,
			URL:       finalURL,
			Title:     title,
			Snippet:   snippet,
			SiteName:  site,
			IsAd:      isAd,
			FetchedAt: now,
		})
	})
	return results
}

type suggestResponse struct {
	Query string `json:"query"`
	Sugs  []struct {
		Q    string `json:"q"`
		Type int    `json:"type"`
	} `json:"sugs"`
}

func parseSuggestions(body []byte, query string, limit int) []Suggestion {
	var resp suggestResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil
	}
	var out []Suggestion
	for _, s := range resp.Sugs {
		if s.Q == "" {
			continue
		}
		out = append(out, Suggestion{
			Query:   query,
			Text:    s.Q,
			SugType: s.Type,
		})
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out
}

func parseHotItems(doc *goquery.Document) []HotItem {
	var items []HotItem
	rank := 0
	doc.Find("div.hot-words-list li, ul.hot-list li, .hot-list-container li").Each(func(_ int, s *goquery.Selection) {
		rank++
		term := strings.TrimSpace(s.Find("a").Text())
		if term == "" {
			// Try plain text of <li> if no <a>
			term = strings.TrimSpace(s.Text())
		}
		// Strip rank number prefix if it is followed by a space or period (e.g. "1 台风" -> "台风").
		// Do NOT strip digits that are part of the term itself (e.g. "2026年世界杯").
		term = stripRankPrefix(term)
		if term == "" {
			return
		}
		label := strings.TrimSpace(s.Find(".label, .hot-label, span[class*='label']").Text())
		items = append(items, HotItem{
			Rank:  rank,
			Term:  term,
			Label: label,
		})
	})
	return items
}

func parseWeixinArticles(doc *goquery.Document, query string) []WeixinArticle {
	now := time.Now().UTC().Format(time.RFC3339)
	var articles []WeixinArticle
	pos := 0
	doc.Find("ul.news-list li").Each(func(_ int, s *goquery.Selection) {
		pos++
		titleEl := s.Find("h3 a, .news-title a")
		title := strings.TrimSpace(titleEl.Text())
		if title == "" {
			return
		}
		href, _ := titleEl.Attr("href")
		// href can be a Sogou redirect or direct mp.weixin.qq.com URL
		articleURL := DecodeSogouURL(href)
		snippet := strings.TrimSpace(s.Find("p.txt-info, .news-summary").Text())
		account := strings.TrimSpace(s.Find("em.account, .account-name, .account").Text())
		dateStr := strings.TrimSpace(s.Find("span.s-p, .news-time, time").Text())
		pubAt := parseWeixinDate(dateStr)
		articles = append(articles, WeixinArticle{
			Query:       query,
			Position:    pos,
			Title:       title,
			URL:         articleURL,
			Account:     account,
			Snippet:     snippet,
			PublishedAt: pubAt,
			FetchedAt:   now,
		})
	})
	return articles
}

var initialStateRE = regexp.MustCompile(`(?s)window\.__INITIAL_STATE__\s*=\s*(\{.+?\});`)

func parseImageResults(body []byte, query string) []ImageResult {
	now := time.Now().UTC().Format(time.RFC3339)
	// Try to extract JSON from window.__INITIAL_STATE__
	m := initialStateRE.FindSubmatch(body)
	if m != nil {
		results := parseImageJSON(m[1], query, now)
		if len(results) > 0 {
			return results
		}
	}
	// Fallback: parse HTML <li> blocks (older page format)
	return parseImageHTML(body, query, now)
}

func parseImageJSON(data []byte, query, now string) []ImageResult {
	var payload struct {
		Data struct {
			Items []struct {
				SrcURL    string `json:"src_url"`
				ThumbURL  string `json:"thumb_url"`
				Title     string `json:"title"`
				Width     int    `json:"width"`
				Height    int    `json:"height"`
				SourceURL string `json:"source_url"`
			} `json:"items"`
			ResultList []struct {
				SrcURL    string `json:"src_url"`
				ThumbURL  string `json:"thumb_url"`
				Title     string `json:"title"`
				Width     int    `json:"width"`
				Height    int    `json:"height"`
				SourceURL string `json:"source_url"`
			} `json:"resultList"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil
	}
	var out []ImageResult
	addItem := func(pos int, src, thumb, title, source string, w, h int) {
		if src == "" {
			return
		}
		out = append(out, ImageResult{
			Query: query, Position: pos,
			Title: title, SrcURL: src, ThumbURL: thumb,
			SourceURL: source, Width: w, Height: h,
			FetchedAt: now,
		})
	}
	for i, it := range payload.Data.Items {
		addItem(i+1, it.SrcURL, it.ThumbURL, it.Title, it.SourceURL, it.Width, it.Height)
	}
	for i, it := range payload.Data.ResultList {
		addItem(i+1, it.SrcURL, it.ThumbURL, it.Title, it.SourceURL, it.Width, it.Height)
	}
	return out
}

func parseImageHTML(body []byte, query, now string) []ImageResult {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil
	}
	var out []ImageResult
	pos := 0
	doc.Find("div.results-list li, .pic-item").Each(func(_ int, s *goquery.Selection) {
		pos++
		src, _ := s.Find("img").Attr("src")
		if src == "" {
			src, _ = s.Find("img").Attr("data-src")
		}
		thumb := src
		title := strings.TrimSpace(s.Find(".pic-title, .title, img").AttrOr("alt", ""))
		source, _ := s.Find("a").Attr("href")
		out = append(out, ImageResult{
			Query: query, Position: pos,
			Title: title, SrcURL: src, ThumbURL: thumb,
			SourceURL: source,
			FetchedAt: now,
		})
	})
	return out
}

// --- helpers ---

func encodeQuery(q string) string {
	return strings.ReplaceAll(q, " ", "+")
}

// stripRankPrefix removes a leading rank number followed by a space or period
// (e.g. "1 台风" -> "台风", "10. 高考" -> "高考") but leaves terms that happen
// to start with digits as part of their content (e.g. "2026年世界杯" unchanged).
func stripRankPrefix(s string) string {
	// Find the index where digit run ends.
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	if end == 0 || end == len(s) {
		return s // no leading digits, or all digits
	}
	// Only strip if the character after digits is a space or punctuation separator.
	next := rune(s[end])
	if next == ' ' || next == '.' || next == '、' || next == '。' {
		return strings.TrimSpace(s[end+1:])
	}
	return s
}

// parseWeixinDate converts a Sogou WeChat relative/absolute date string to RFC3339 UTC.
// Returns empty string if unparseable.
func parseWeixinDate(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.UTC
	}
	now := time.Now().In(loc)
	switch {
	case s == "刚刚":
		return now.UTC().Format(time.RFC3339)
	case strings.HasSuffix(s, "分钟前"):
		n, _ := strconv.Atoi(strings.TrimSuffix(s, "分钟前"))
		return now.Add(-time.Duration(n) * time.Minute).UTC().Format(time.RFC3339)
	case strings.HasSuffix(s, "小时前"):
		n, _ := strconv.Atoi(strings.TrimSuffix(s, "小时前"))
		return now.Add(-time.Duration(n) * time.Hour).UTC().Format(time.RFC3339)
	case s == "昨天":
		return now.AddDate(0, 0, -1).UTC().Format(time.RFC3339)
	case strings.HasSuffix(s, "天前"):
		n, _ := strconv.Atoi(strings.TrimSuffix(s, "天前"))
		return now.AddDate(0, 0, -n).UTC().Format(time.RFC3339)
	default:
		// Try absolute formats: "YYYY-MM-DD", "YYYY年MM月DD日"
		for _, layout := range []string{"2006-01-02", "2006年01月02日", "01月02日"} {
			t, err := time.ParseInLocation(layout, s, loc)
			if err == nil {
				if t.Year() == 0 {
					t = t.AddDate(now.Year(), 0, 0)
				}
				return t.UTC().Format(time.RFC3339)
			}
		}
	}
	return ""
}
