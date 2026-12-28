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
	reTMeChannel = regexp.MustCompile(`(?i)(?:https?://)?(?:t\.me|telegram\.me)/(?:s/)?([A-Za-z][A-Za-z0-9_]{3,31})(?:/(\d+))?`)
	reAtChannel  = regexp.MustCompile(`@([A-Za-z][A-Za-z0-9_]{4,31})\b`)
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

// DiscoverBing searches Bing for `site:t.me/s/ <keyword>` with multi-page offset support.
func DiscoverBing(ctx context.Context, client *http.Client, keyword string, page int, isAdult bool) ([]RawItem, error) {
	if page <= 0 {
		page = 1
	}
	first := (page-1)*15 + 1
	q := fmt.Sprintf("site:t.me/s/ %s", keyword)
	if page%2 == 0 {
		q = fmt.Sprintf("site:t.me %s", keyword)
	}
	u := fmt.Sprintf("https://www.bing.com/search?q=%s&count=20&first=%d", url.QueryEscape(q), first)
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
		cite := strings.TrimSpace(sel.Find("cite, .b_attribution").Text())
		title := strings.TrimSpace(a.Text())
		snippet := strings.TrimSpace(sel.Find(".b_caption p, p").First().Text())
		ch, postURL := parseTMeTarget(cite)
		if ch == "" {
			ch, postURL = parseTMeTarget(href)
		}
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

// DiscoverDuckDuckGo queries DuckDuckGo HTML endpoint with rotating query angles per page.
func DiscoverDuckDuckGo(ctx context.Context, client *http.Client, keyword string, page int, isAdult bool) ([]RawItem, error) {
	if page <= 0 {
		page = 1
	}
	var q string
	switch page {
	case 1:
		q = fmt.Sprintf("site:t.me/s/ %s", keyword)
	case 2:
		q = fmt.Sprintf("site:t.me %s 资源 OR 分享", keyword)
	case 3:
		q = fmt.Sprintf("site:t.me/s/ %s 下载 OR 破解 OR 合集", keyword)
	default:
		q = fmt.Sprintf("site:t.me %s channel %d", keyword, page)
	}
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
		if parsed, err := url.Parse(href); err == nil {
			if uddg := parsed.Query().Get("uddg"); uddg != "" {
				href = uddg
			}
		}
		title := strings.TrimSpace(a.Text())
		snippet := strings.TrimSpace(sel.Find(".result__snippet").First().Text())
		displayURL := strings.TrimSpace(sel.Find(".result__url").First().Text())
		ch, postURL := parseTMeTarget(href)
		if ch == "" {
			ch, postURL = parseTMeTarget(displayURL)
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

// DiscoverYandex queries Yandex for `site:t.me/s/ <keyword>` with multi-page `p=` support.
func DiscoverYandex(ctx context.Context, client *http.Client, keyword string, page int, isAdult bool) ([]RawItem, error) {
	if page <= 0 {
		page = 1
	}
	q := fmt.Sprintf("site:t.me/s/ %s", keyword)
	u := fmt.Sprintf("https://yandex.com/search/?text=%s&p=%d", url.QueryEscape(q), page-1)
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

// DiscoverTGStat searches public TGStat directory pages with `page=` pagination.
func DiscoverTGStat(ctx context.Context, client *http.Client, keyword string, page int, isAdult bool) ([]RawItem, error) {
	if page <= 0 {
		page = 1
	}
	u := fmt.Sprintf("https://tgstat.com/en/channels/search?q=%s&page=%d", url.QueryEscape(keyword), page)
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

// DiscoverFromTGGraph mines newly referenced public @channels and t.me/ links across
// sliding batches of seed channels + historical &before= cursors so every page keeps uncovering fresh channels.
func DiscoverFromTGGraph(
	ctx context.Context,
	client *http.Client,
	tgBase, keyword string,
	page int,
	cursors map[string]string,
	seedChannels []string,
	isAdult bool,
) ([]RawItem, map[string]string, bool) {
	return DiscoverFromTGGraphMultiLang(ctx, client, tgBase, keyword, nil, nil, page, cursors, seedChannels, isAdult)
}

// DiscoverFromTGGraphMultiLang extends TG-graph discovery with language-aware keyword routing.
func DiscoverFromTGGraphMultiLang(
	ctx context.Context,
	client *http.Client,
	tgBase, keyword string,
	translatedQueries map[string]string,
	chanLangMap map[string]string,
	page int,
	cursors map[string]string,
	seedChannels []string,
	isAdult bool,
) ([]RawItem, map[string]string, bool) {
	if len(seedChannels) == 0 {
		if isAdult {
			seedChannels = DefaultAdultChannelNames()
		} else {
			seedChannels = DefaultConventionalChannelNames()
		}
	}
	if page <= 0 {
		page = 1
	}

	const batchSize = 12
	startIdx := (page - 1) * batchSize
	var batch []string
	hasMoreSeeds := false

	if startIdx < len(seedChannels) {
		endIdx := startIdx + batchSize
		if endIdx > len(seedChannels) {
			endIdx = len(seedChannels)
		}
		batch = seedChannels[startIdx:endIdx]
		hasMoreSeeds = endIdx < len(seedChannels)
	} else if len(seedChannels) > 0 {
		// Wrap around to earlier channels using their saved &before= historical cursors
		wrapped := startIdx % len(seedChannels)
		endIdx := wrapped + batchSize
		if endIdx > len(seedChannels) {
			endIdx = len(seedChannels)
		}
		batch = seedChannels[wrapped:endIdx]
		hasMoreSeeds = page < 8
	}

	known := make(map[string]struct{}, len(seedChannels))
	for _, s := range seedChannels {
		known[normalizeChannelName(s)] = struct{}{}
	}

	discovered := make(map[string]RawItem)
	newCursors := make(map[string]string)

	for _, seed := range batch {
		if ctx.Err() != nil {
			break
		}
		seedNorm := normalizeChannelName(seed)
		beforeID := ""
		if cursors != nil {
			beforeID = cursors["disc:"+seedNorm]
		}
		searchKW := keyword
		if len(translatedQueries) > 0 && len(chanLangMap) > 0 {
			if chLang := chanLangMap[seedNorm]; chLang != "" && chLang != "zh" {
				if q := strings.TrimSpace(translatedQueries[chLang]); q != "" {
					searchKW = q
				}
			}
		}
		posts, oldestID, err := ScrapeTGChannel(ctx, client, tgBase, seed, searchKW, beforeID, isAdult, ModePosts, 14)
		if err != nil {
			continue
		}
		if oldestID != "" && oldestID != beforeID {
			newCursors["disc:"+seedNorm] = oldestID
		}
		for _, p := range posts {
			if _, exists := discovered[seedNorm]; !exists && strings.Contains(strings.ToLower(p.Title+"\n"+p.Snippet), strings.ToLower(searchKW)) {
				postURL := p.PostURL
				if postURL == "" {
					postURL = "https://t.me/" + seedNorm
				}
				discovered[seedNorm] = RawItem{
					Title:          "@" + seedNorm + " · " + p.Title,
					Snippet:        p.Snippet,
					Kind:           "channel",
					IsAdult:        isAdult,
					Channel:        seedNorm,
					Source:         "discover:tggraph",
					PostURL:        postURL,
					DiscoveredChan: seedNorm,
					Datetime:       p.Datetime,
					Links: []ResourceLink{{
						Type:    "telegram",
						URL:     postURL,
						Source:  "discover:tggraph",
						Channel: seedNorm,
						PostURL: postURL,
					}},
				}
			}
			blob := p.Title + "\n" + p.Snippet
			for _, m := range reTMeChannel.FindAllStringSubmatch(blob, 8) {
				if len(m) < 2 {
					continue
				}
				ch := normalizeChannelName(m[1])
				if ch == "" || strings.HasSuffix(ch, "bot") {
					continue
				}
				if _, bad := reservedTMe[ch]; bad {
					continue
				}
				if _, exists := discovered[ch]; exists {
					continue
				}
				tag := "关联发现"
				if _, already := known[ch]; !already {
					tag = "新频道发现"
				}
				chURL := "https://t.me/" + ch
				discovered[ch] = RawItem{
					Title:          "[" + tag + "] @" + ch,
					Snippet:        "在 @" + seedNorm + " 的「" + truncateRunes(p.Title, 36) + "」中被提及",
					Kind:           "channel",
					IsAdult:        isAdult,
					Channel:        ch,
					Source:         "discover:tggraph",
					PostURL:        chURL,
					DiscoveredChan: ch,
					Datetime:       p.Datetime,
					Links: []ResourceLink{{
						Type:    "telegram",
						URL:     chURL,
						Source:  "discover:tggraph",
						Channel: ch,
						PostURL: chURL,
					}},
				}
			}
			for _, m := range reAtChannel.FindAllStringSubmatch(blob, 8) {
				if len(m) < 2 {
					continue
				}
				ch := normalizeChannelName(m[1])
				if ch == "" || strings.HasSuffix(ch, "bot") {
					continue
				}
				if _, exists := discovered[ch]; exists {
					continue
				}
				chURL := "https://t.me/" + ch
				discovered[ch] = RawItem{
					Title:          "[关联提及] @" + ch,
					Snippet:        "在 @" + seedNorm + " 的「" + truncateRunes(p.Title, 36) + "」中被提及",
					Kind:           "channel",
					IsAdult:        isAdult,
					Channel:        ch,
					Source:         "discover:tggraph",
					PostURL:        chURL,
					DiscoveredChan: ch,
					Datetime:       p.Datetime,
					Links: []ResourceLink{{
						Type:    "telegram",
						URL:     chURL,
						Source:  "discover:tggraph",
						Channel: ch,
						PostURL: chURL,
					}},
				}
			}
		}
	}

	out := make([]RawItem, 0, len(discovered))
	for _, it := range discovered {
		out = append(out, it)
	}
	return out, newCursors, hasMoreSeeds || len(newCursors) > 0
}
