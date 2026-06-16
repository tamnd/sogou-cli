package sogou

import "time"

// Site constants.
const (
	Host          = "sogou.com"
	WebBaseURL    = "https://www.sogou.com"
	WeixinBaseURL = "https://weixin.sogou.com"
	PicBaseURL    = "https://pic.sogou.com"
	TopBaseURL    = "https://top.sogou.com"
	SugURL        = "https://www.sogou.com/suggnew/ajajreq"

	DefaultDelay   = 1 * time.Second
	DefaultRetries = 3
	DefaultTimeout = 15 * time.Second
)

// BrowserUA is a real browser User-Agent that reduces anti-bot friction on Sogou SERPs.
const BrowserUA = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

// Config holds runtime configuration for a Client.
type Config struct {
	BaseURL   string        // sogou web base URL (default WebBaseURL)
	UserAgent string        // HTTP User-Agent header
	Rate      time.Duration // minimum gap between requests
	Retries   int           // retry attempts on 429/5xx
	Timeout   time.Duration // per-request HTTP timeout
}

// DefaultConfig returns sensible, polite defaults for scraping Sogou.
func DefaultConfig() Config {
	return Config{
		BaseURL:   WebBaseURL,
		UserAgent: BrowserUA,
		Rate:      DefaultDelay,
		Retries:   DefaultRetries,
		Timeout:   DefaultTimeout,
	}
}
