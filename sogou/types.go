package sogou

// SearchResult is one result row from a Sogou web SERP page.
type SearchResult struct {
	Query     string `json:"query"`
	Position  int    `json:"position"`
	URL       string `json:"url"`
	Title     string `json:"title"`
	Snippet   string `json:"snippet"`
	SiteName  string `json:"site_name"`
	IsAd      bool   `json:"is_ad"`
	FetchedAt string `json:"fetched_at"`
}

// Suggestion is one autocomplete suggestion returned by the Sogou suggest API.
type Suggestion struct {
	Query   string `json:"query"`
	Text    string `json:"text"`
	SugType int    `json:"sug_type"`
}

// HotItem is one trending search term from Sogou's hot-search list.
type HotItem struct {
	Rank  int    `json:"rank"`
	Term  string `json:"term"`
	Label string `json:"label"` // "热", "新", "爆", or empty
}

// WeixinArticle is one WeChat public-account article from the Sogou WeChat search.
type WeixinArticle struct {
	Query       string `json:"query"`
	Position    int    `json:"position"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Account     string `json:"account"`
	Snippet     string `json:"snippet"`
	PublishedAt string `json:"published_at"` // RFC3339 UTC or empty
	FetchedAt   string `json:"fetched_at"`
}

// ImageResult is one image from a Sogou image search results page.
type ImageResult struct {
	Query     string `json:"query"`
	Position  int    `json:"position"`
	Title     string `json:"title"`
	SrcURL    string `json:"src_url"`
	ThumbURL  string `json:"thumb_url"`
	SourceURL string `json:"source_url"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	FetchedAt string `json:"fetched_at"`
}
