package sogou

import (
	"context"
	"strings"
	"time"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// domain.go exposes sogou as a kit Domain so a multi-domain host enables it
// with a single blank import:
//
//	import _ "github.com/tamnd/sogou-cli/sogou"
//
// The same Domain builds the standalone sogou binary (see cli/root.go).
func init() { kit.Register(Domain{}) }

// Domain is the Sogou driver. It carries no state; the per-run client is built
// by the factory Register hands kit.
type Domain struct{}

// Info describes the scheme, hosts, and binary identity.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "sogou",
		Hosts:  []string{"sogou.com", "www.sogou.com", "weixin.sogou.com", "pic.sogou.com", "top.sogou.com"},
		Identity: kit.Identity{
			Binary: "sogou",
			Short:  "Sogou (搜狗) Chinese search engine from the terminal",
			Long: `sogou turns Sogou's public search surfaces into a fast, scriptable command line.

Fetch web search results, WeChat article searches, autocomplete suggestions, hot
search terms, and image search results -- all over plain HTTPS, no API key required.

Quick start:
  sogou search "golang tutorial"        web search results
  sogou suggest "go lang"               autocomplete suggestions
  sogou hot                             today's hot search terms
  sogou weixin "Go 语言"                WeChat article search
  sogou images "Go gopher"              image search results`,
			Site: "sogou.com",
			Repo: "https://github.com/tamnd/sogou-cli",
		},
	}
}

// Register installs the client factory and all Sogou operations onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{
		Name:    "search",
		Group:   "search",
		Summary: "Web search results for a query",
		Args: []kit.Arg{
			{Name: "query", Help: "search query"},
		},
	}, searchOp)

	kit.Handle(app, kit.OpMeta{
		Name:    "suggest",
		Group:   "search",
		Summary: "Autocomplete suggestions for a query prefix",
		Args: []kit.Arg{
			{Name: "query", Help: "query prefix"},
		},
	}, suggestOp)

	kit.Handle(app, kit.OpMeta{
		Name:    "hot",
		Group:   "search",
		Summary: "Hot search terms from Sogou",
	}, hotOp)

	kit.Handle(app, kit.OpMeta{
		Name:    "weixin",
		Group:   "search",
		Summary: "WeChat public-account article search",
		Args: []kit.Arg{
			{Name: "query", Help: "search query"},
		},
	}, weixinOp)

	kit.Handle(app, kit.OpMeta{
		Name:    "images",
		Group:   "search",
		Summary: "Image search results",
		Args: []kit.Arg{
			{Name: "query", Help: "search query"},
		},
	}, imagesOp)
}

// newClient builds a Client from the kit Config resolved at startup.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	return NewClientWithConfig(c), nil
}

// --- input structs ---

type searchInput struct {
	Query  string  `kit:"arg"         help:"search query"`
	Page   int     `kit:"flag"        help:"result page (1-based)" default:"1"`
	Pages  int     `kit:"flag"        help:"number of pages to fetch"  default:"1"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Client *Client `kit:"inject"`
}

type suggestInput struct {
	Query  string  `kit:"arg"          help:"query prefix"`
	Limit  int     `kit:"flag,inherit" help:"max suggestions"`
	Client *Client `kit:"inject"`
}

type hotInput struct {
	Limit  int     `kit:"flag,inherit" help:"max items"`
	Client *Client `kit:"inject"`
}

type weixinInput struct {
	Query  string  `kit:"arg"          help:"search query"`
	Page   int     `kit:"flag"         help:"result page (1-based)" default:"1"`
	Pages  int     `kit:"flag"         help:"number of pages to fetch" default:"1"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Client *Client `kit:"inject"`
}

type imagesInput struct {
	Query  string  `kit:"arg"          help:"search query"`
	Page   int     `kit:"flag"         help:"page number (1-based)" default:"1"`
	Pages  int     `kit:"flag"         help:"number of pages to fetch" default:"1"`
	Size   int     `kit:"flag"         help:"page size" default:"48"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Client *Client `kit:"inject"`
}

// --- handlers ---

func searchOp(ctx context.Context, in searchInput, emit func(SearchResult) error) error {
	n := 0
	pages := in.Pages
	if pages < 1 {
		pages = 1
	}
	for p := in.Page; p < in.Page+pages; p++ {
		results, err := in.Client.Search(ctx, in.Query, p)
		if err != nil {
			return mapErr(err)
		}
		if len(results) == 0 {
			break
		}
		for _, r := range results {
			if err := emit(r); err != nil {
				return err
			}
			n++
			if in.Limit > 0 && n >= in.Limit {
				return nil
			}
		}
		if p < in.Page+pages-1 {
			time.Sleep(in.Client.cfg.Rate)
		}
	}
	return nil
}

func suggestOp(ctx context.Context, in suggestInput, emit func(Suggestion) error) error {
	suggestions, err := in.Client.Suggest(ctx, in.Query, in.Limit)
	if err != nil {
		return mapErr(err)
	}
	for _, s := range suggestions {
		if err := emit(s); err != nil {
			return err
		}
	}
	return nil
}

func hotOp(ctx context.Context, in hotInput, emit func(HotItem) error) error {
	items, err := in.Client.Hot(ctx, in.Limit)
	if err != nil {
		return mapErr(err)
	}
	for _, h := range items {
		if err := emit(h); err != nil {
			return err
		}
	}
	return nil
}

func weixinOp(ctx context.Context, in weixinInput, emit func(WeixinArticle) error) error {
	n := 0
	pages := in.Pages
	if pages < 1 {
		pages = 1
	}
	for p := in.Page; p < in.Page+pages; p++ {
		articles, err := in.Client.Weixin(ctx, in.Query, p)
		if err != nil {
			return mapErr(err)
		}
		if len(articles) == 0 {
			break
		}
		for _, a := range articles {
			if err := emit(a); err != nil {
				return err
			}
			n++
			if in.Limit > 0 && n >= in.Limit {
				return nil
			}
		}
		if p < in.Page+pages-1 {
			time.Sleep(in.Client.cfg.Rate)
		}
	}
	return nil
}

func imagesOp(ctx context.Context, in imagesInput, emit func(ImageResult) error) error {
	n := 0
	size := in.Size
	if size <= 0 {
		size = 48
	}
	pages := in.Pages
	if pages < 1 {
		pages = 1
	}
	for p := 0; p < pages; p++ {
		start := ((in.Page - 1 + p) * size)
		results, err := in.Client.Images(ctx, in.Query, start, size)
		if err != nil {
			return mapErr(err)
		}
		if len(results) == 0 {
			break
		}
		for _, r := range results {
			if err := emit(r); err != nil {
				return err
			}
			n++
			if in.Limit > 0 && n >= in.Limit {
				return nil
			}
		}
		if p < pages-1 {
			time.Sleep(in.Client.cfg.Rate)
		}
	}
	return nil
}

// --- Resolver (URI driver) ---

// Classify turns a Sogou URL into (uriType, id) for the kit URI driver.
func (Domain) Classify(input string) (uriType, id string, err error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", "", errs.Usage("sogou: empty input")
	}
	// Treat any non-URL as a search query
	if !strings.HasPrefix(input, "http") {
		return "search", input, nil
	}
	return "search", input, nil
}

// Locate returns the canonical URL for a (type, id).
func (Domain) Locate(uriType, id string) (string, error) {
	switch uriType {
	case "search":
		return WebBaseURL + "/web?query=" + encodeQuery(id), nil
	default:
		return "", errs.Usage("sogou has no resource type %q", uriType)
	}
}

// mapErr translates library errors to kit error kinds with the right exit codes.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	var ce *CodeError
	if isCodeErr(err, &ce) {
		switch ce.Code {
		case ExitNotFound:
			return errs.NotFound("%s", ce.Msg)
		case ExitBlocked:
			return errs.RateLimited("%s", ce.Msg)
		}
	}
	return err
}

func isCodeErr(err error, target **CodeError) bool {
	if ce, ok := err.(*CodeError); ok {
		*target = ce
		return true
	}
	return false
}
