package miaosou

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

var (
	reTMeChannel = regexp.MustCompile(`(?i)https?://(?:t\.me|telegram\.me)/(?:s/)?([A-Za-z][A-Za-z0-9_]{3,31})(?:/(\d+))?`)
	reservedTMe  = map[string]struct{}{
		"s": {}, "joinchat": {}, "addstickers": {}, "proxy": {}, "socks": {},
		"share": {}, "iv": {}, "login": {}, "c": {}, "boost": {}, "addlist": {},
	}
)

func parseTMeTarget(rawURL string) (channel string, postURL string) {
	m := reTMeChannel.FindStringSubmatch(rawURL)
	if len(m) < 2 {
		return "", ""
	}
	ch := strings.TrimSpace(m[1])
	if _, bad := reservedTMe[strings.ToLower(ch)]; bad {
		return "", ""
	}
	if len(m) >= 3 && m[2] != "" {
		return ch, fmt.Sprintf("https://t.me/%s/%s", ch, m[2])
	}
	return ch, fmt.Sprintf("https://t.me/%s", ch)
}

// DiscoverBing searches Bing for `site:t.me/s/ <keyword>` and extracts public Telegram channels & posts.
func DiscoverBing(ctx context.Context, client *http.Client, keyword string, isAdult bool) ([]RawItem, error) {
	q := fmt.Sprintf("site:t.me/s/ %s", keyword)
	u := "https://www.bing.com/search?q=" + url.QueryEscape(q) + "&count=20"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", DefaultUserAgent)
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bing status %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}

	var items []RawItem
	doc.Find("li.b_algo").Each(func(_ int, sel *goquery.Selection) {
		a := sel.Find("h2 a").First()
		href, _ := a.Attr("href")
		title := strings.TrimSpace(a.Text())
		snippet := strings.TrimSpace(sel.Find(".b_caption p, p").First().Text())
		ch, postURL := parseTMeTarget(href)
		if ch == "" {
			ch, postURL = parseTMeTarget(sel.Text())
		}
		if ch == "" || title == "" {
			return
		}
		items = append(items, RawItem{
			Title:          title,
			Snippet:        snippet,
			Kind:           "channel",
			IsAdult:        isAdult,
			Channel:        ch,
			Source:         "discover:bing",
			PostURL:        postURL,
			DiscoveredChan: ch,
			Datetime:       time.Now(),
			Links: []ResourceLink{{
				Type:    "telegram",
				URL:     postURL,
				Source:  "discover:bing",
				Channel: ch,
				PostURL: postURL,
			}},
		})
	})
	return items, nil
}

// DiscoverDuckDuckGo queries DuckDuckGo HTML endpoint for `site:t.me/s/ <keyword>`.
func DiscoverDuckDuckGo(ctx context.Context, client *http.Client, keyword string, isAdult bool) ([]RawItem, error) {
	q := fmt.Sprintf("site:t.me/s/ %s", keyword)
	u := "https://html.duckduckgo.com/html/?q=" + url.QueryEscape(q)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", DefaultUserAgent)
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ddg status %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}

	var items []RawItem
	doc.Find(".result").Each(func(_ int, sel *goquery.Selection) {
		a := sel.Find("a.result__a").First()
		href, _ := a.Attr("href")
		// DuckDuckGo wraps links in //duckduckgo.com/l/?uddg=<encoded>
		if parsed, err := url.Parse(href); err == nil {
			if uddg := parsed.Query().Get("uddg"); uddg != "" {
				href = uddg
			}
		}
		title := strings.TrimSpace(a.Text())
		snippet := strings.TrimSpace(sel.Find(".result__snippet").First().Text())
		ch, postURL := parseTMeTarget(href)
		if ch == "" || title == "" {
			return
		}
		items = append(items, RawItem{
			Title:          title,
			Snippet:        snippet,
			Kind:           "channel",
			IsAdult:        isAdult,
			Channel:        ch,
			Source:         "discover:ddg",
			PostURL:        postURL,
			DiscoveredChan: ch,
			Datetime:       time.Now(),
			Links: []ResourceLink{{
				Type:    "telegram",
				URL:     postURL,
				Source:  "discover:ddg",
				Channel: ch,
				PostURL: postURL,
			}},
		})
	})
	return items, nil
}

// DiscoverYandex queries Yandex for `site:t.me/s/ <keyword>` (strong coverage for niche/international resources).
func DiscoverYandex(ctx context.Context, client *http.Client, keyword string, isAdult bool) ([]RawItem, error) {
	q := fmt.Sprintf("site:t.me/s/ %s", keyword)
	u := "https://yandex.com/search/?text=" + url.QueryEscape(q)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", DefaultUserAgent)
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("yandex status %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}

	var items []RawItem
	doc.Find("li.serp-item").Each(func(_ int, sel *goquery.Selection) {
		a := sel.Find("a[href]").First()
		href, _ := a.Attr("href")
		title := strings.TrimSpace(sel.Find("h2, .OrganicTitle-LinkText").First().Text())
		snippet := strings.TrimSpace(sel.Find(".OrganicTextContentSpan, .TextContainer").First().Text())
		ch, postURL := parseTMeTarget(href)
		if ch == "" || title == "" {
			return
		}
		items = append(items, RawItem{
			Title:          title,
			Snippet:        snippet,
			Kind:           "channel",
			IsAdult:        isAdult,
			Channel:        ch,
			Source:         "discover:yandex",
			PostURL:        postURL,
			DiscoveredChan: ch,
			Datetime:       time.Now(),
			Links: []ResourceLink{{
				Type:    "telegram",
				URL:     postURL,
				Source:  "discover:yandex",
				Channel: ch,
				PostURL: postURL,
			}},
		})
	})
	return items, nil
}

// DiscoverTGStat searches public TGStat directory pages for channels matching keyword.
func DiscoverTGStat(ctx context.Context, client *http.Client, keyword string, isAdult bool) ([]RawItem, error) {
	u := "https://tgstat.com/en/channels/search?q=" + url.QueryEscape(keyword)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", DefaultUserAgent)
	req.Header.Set("Accept-Language", "en-US,en;q=0.9,zh-CN;q=0.8")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tgstat status %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}

	seen := make(map[string]struct{})
	var items []RawItem
	doc.Find("a[href*='/channel/@']").Each(func(_ int, a *goquery.Selection) {
		href, _ := a.Attr("href")
		idx := strings.Index(href, "/channel/@")
		if idx < 0 {
			return
		}
		rest := href[idx+len("/channel/@"):]
		if slash := strings.IndexByte(rest, '/'); slash >= 0 {
			rest = rest[:slash]
		}
		ch := normalizeChannelName(rest)
		if ch == "" {
			return
		}
		if _, ok := seen[ch]; ok {
			return
		}
		seen[ch] = struct{}{}
		title := strings.TrimSpace(a.Text())
		if title == "" {
			title = "@" + ch
		}
		postURL := "https://t.me/" + ch
		items = append(items, RawItem{
			Title:          title,
			Snippet:        "TGStat 发现的公开频道 @" + ch,
			Kind:           "channel",
			IsAdult:        isAdult,
			Channel:        ch,
			Source:         "discover:tgstat",
			PostURL:        postURL,
			DiscoveredChan: ch,
			Datetime:       time.Now(),
			Links: []ResourceLink{{
				Type:    "telegram",
				URL:     postURL,
				Source:  "discover:tgstat",
				Channel: ch,
				PostURL: postURL,
			}},
		})
	})
	return items, nil
}
