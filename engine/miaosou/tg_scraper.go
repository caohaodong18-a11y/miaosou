package miaosou

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

var (
	reCloudPatterns = []struct {
		Type string
		Re   *regexp.Regexp
	}{
		{"quark", regexp.MustCompile(`https?://pan\.quark\.cn/s/[A-Za-z0-9_-]+`)},
		{"aliyun", regexp.MustCompile(`https?://(?:www\.)?(?:aliyundrive|alipan)\.com/s/[A-Za-z0-9_-]+`)},
		{"baidu", regexp.MustCompile(`https?://pan\.baidu\.com/s/[A-Za-z0-9_-]+(?:\?pwd=[A-Za-z0-9]+)?`)},
		{"115", regexp.MustCompile(`https?://(?:115\.com|115cdn\.com|anxia\.com)/s/[A-Za-z0-9_-]+(?:\?password=[A-Za-z0-9]+)?`)},
		{"uc", regexp.MustCompile(`https?://drive\.uc\.cn/s/[A-Za-z0-9_-]+`)},
		{"123", regexp.MustCompile(`https?://(?:www\.)?(?:123pan|123684|123865|123912|123865|123912|123684)\.(?:com|cn)/s/[A-Za-z0-9_-]+`)},
		{"tianyi", regexp.MustCompile(`https?://cloud\.189\.cn/(?:t/[A-Za-z0-9_-]+|web/share\?code=[A-Za-z0-9_-]+)`)},
		{"xunlei", regexp.MustCompile(`https?://pan\.xunlei\.com/s/[A-Za-z0-9_-]+`)},
		{"mobile", regexp.MustCompile(`https?://caiyun\.139\.com/[A-Za-z0-9/?=&_-]+`)},
		{"pikpak", regexp.MustCompile(`https?://mypikpak\.com/s/[A-Za-z0-9_-]+`)},
		// International high-frequency file hosts for cracked software & adult games
		{"gofile", regexp.MustCompile(`https?://gofile\.io/d/[A-Za-z0-9_-]+`)},
		{"pixeldrain", regexp.MustCompile(`https?://pixeldrain\.com/(?:u|l)/[A-Za-z0-9_-]+`)},
		{"mega", regexp.MustCompile(`https?://mega\.nz/(?:file|folder)/[A-Za-z0-9_#-]+`)},
		{"mediafire", regexp.MustCompile(`https?://(?:www\.)?mediafire\.com/(?:file|folder)/[A-Za-z0-9_/-]+`)},
		{"buzzheavier", regexp.MustCompile(`https?://(?:buzzheavier\.com|bzzhr\.co)/[A-Za-z0-9_-]+`)},
		{"qiwi", regexp.MustCompile(`https?://qiwi\.gg/file/[A-Za-z0-9_-]+`)},
		{"1fichier", regexp.MustCompile(`https?://1fichier\.com/\?[A-Za-z0-9]+`)},
		{"workupload", regexp.MustCompile(`https?://workupload\.com/(?:file|archive)/[A-Za-z0-9]+`)},
		{"magnet", regexp.MustCompile(`magnet:\?xt=urn:btih:[A-Za-z0-9]{32,40}[^\s"'<>]*`)},
		{"ed2k", regexp.MustCompile(`ed2k://\|file\|[^\s"'<>]+`)},
	}
	reGenericURL = regexp.MustCompile(`https?://[^\s"'<>()]+`)
	rePwdExtract = regexp.MustCompile(`(?i)(?:提取码|访问码|解压码|解压密码|密码|pwd|pass(?:word)?|code)\s*[:：=]?\s*([A-Za-z0-9_.@-]{4,16})`)
	reBgImageURL = regexp.MustCompile(`url\(['"]?(https?://[^'")]+)['"]?\)`)
	reHashtag    = regexp.MustCompile(`#([\p{L}\p{N}_]{2,24})`)
)

// ScrapeTGChannel fetches https://<tgBase>/s/<channel>?q=<keyword>[&before=<beforeMsgID>]
// and returns parsed items along with the oldest numeric message ID for deep history pagination.
func ScrapeTGChannel(
	ctx context.Context,
	client *http.Client,
	tgBase string,
	channel string,
	keyword string,
	beforeMsgID string,
	isAdult bool,
	mode SearchMode,
	maxItems int,
) ([]RawItem, string, error) {
	ch := normalizeChannelName(channel)
	if ch == "" {
		return nil, "", nil
	}
	if maxItems <= 0 {
		maxItems = 25
	}

	targetURL := fmt.Sprintf("%s/s/%s?q=%s", strings.TrimRight(tgBase, "/"), url.PathEscape(ch), url.QueryEscape(keyword))
	if b := strings.TrimSpace(beforeMsgID); b != "" {
		targetURL += "&before=" + url.QueryEscape(b)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", DefaultUserAgent)
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	resp, err := client.Do(req)
	if err != nil {
		RecordChannelOutcome(ch, false, 0, err.Error())
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		errMsg := fmt.Sprintf("HTTP %d", resp.StatusCode)
		RecordChannelOutcome(ch, false, 0, errMsg)
		return nil, "", fmt.Errorf("tg status %d for %s", resp.StatusCode, ch)
	}

	limited := io.LimitReader(resp.Body, 2<<20) // 2 MB cap per channel page
	items, oldestID, parseErr := ParseTGChannelHTMLWithCursor(limited, ch, isAdult, mode, maxItems)
	if parseErr != nil {
		RecordChannelOutcome(ch, false, 0, parseErr.Error())
		return nil, "", parseErr
	}
	RecordChannelOutcome(ch, true, len(items), "")
	return items, oldestID, nil
}

// ParseTGChannelHTML parses Telegram web preview HTML into normalized RawItems.
func ParseTGChannelHTML(r io.Reader, channel string, isAdult bool, mode SearchMode, maxItems int) ([]RawItem, error) {
	items, _, err := ParseTGChannelHTMLWithCursor(r, channel, isAdult, mode, maxItems)
	return items, err
}

// ParseTGChannelHTMLWithCursor parses Telegram preview HTML in a single DOM pass (no per-message HTML re-parsing)
// and extracts the oldest message ID so callers can paginate deeper via &before=<oldestID>.
func ParseTGChannelHTMLWithCursor(r io.Reader, channel string, isAdult bool, mode SearchMode, maxItems int) ([]RawItem, string, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, "", err
	}

	var items []RawItem
	var oldestNum int64 = -1

	doc.Find(".tgme_widget_message_wrap .tgme_widget_message").EachWithBreak(func(_ int, sel *goquery.Selection) bool {
		dataPost, _ := sel.Attr("data-post") // e.g. "Quark_Movies/12345"
		if slash := strings.LastIndexByte(dataPost, '/'); slash >= 0 {
			if idNum, err := strconv.ParseInt(dataPost[slash+1:], 10, 64); err == nil && idNum > 0 {
				if oldestNum < 0 || idNum < oldestNum {
					oldestNum = idNum
				}
			}
		}

		if maxItems > 0 && len(items) >= maxItems {
			return true
		}

		postURL := ""
		if dataPost != "" {
			postURL = "https://t.me/" + strings.TrimPrefix(dataPost, "/")
		} else {
			postURL = "https://t.me/" + channel
		}

		textNode := sel.Find(".tgme_widget_message_text").First()
		if textNode.Length() == 0 {
			return true
		}

		// Zero-reparse single-pass DOM extraction preserving <br> line breaks + hrefs
		plainText, hrefs := extractNodeTextAndHrefs(textNode.Get(0))
		if strings.TrimSpace(plainText) == "" {
			return true
		}

		var dt time.Time
		if timeStr, ok := sel.Find("time.time").First().Attr("datetime"); ok {
			if parsed, err := time.Parse(time.RFC3339, timeStr); err == nil {
				dt = parsed
			}
		}

		links := extractLinks(plainText, hrefs, channel, postURL, dt, mode == ModePosts)
		if mode == ModePan && len(links) == 0 {
			return true
		}

		var images []string
		sel.Find(".tgme_widget_message_photo_wrap, .tgme_widget_message_video_thumb").Each(func(_ int, el *goquery.Selection) {
			if style, ok := el.Attr("style"); ok {
				if m := reBgImageURL.FindStringSubmatch(style); len(m) > 1 {
					if !containsStr(images, m[1]) && len(images) < 4 {
						images = append(images, m[1])
					}
				}
			}
		})

		var tags []string
		for _, m := range reHashtag.FindAllStringSubmatch(plainText, 6) {
			if len(m) > 1 && !containsStr(tags, m[1]) {
				tags = append(tags, m[1])
			}
		}

		title := extractPostTitle(plainText)
		kind := "pan"
		if mode == ModePosts {
			kind = "post"
		}

		items = append(items, RawItem{
			Title:    title,
			Snippet:  plainText,
			Kind:     kind,
			IsAdult:  isAdult,
			Channel:  channel,
			Source:   "tg:" + channel,
			PostURL:  postURL,
			Links:    links,
			Images:   images,
			Tags:     tags,
			Datetime: dt,
		})
		return true
	})

	oldestStr := ""
	if oldestNum > 0 {
		oldestStr = strconv.FormatInt(oldestNum, 10)
	}
	return items, oldestStr, nil
}

// extractNodeTextAndHrefs walks an *html.Node subtree once to extract clean line-broken text and all http(s) hrefs.
func extractNodeTextAndHrefs(root *html.Node) (string, []string) {
	if root == nil {
		return "", nil
	}
	var sb strings.Builder
	var hrefs []string
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		switch n.Type {
		case html.TextNode:
			sb.WriteString(n.Data)
		case html.ElementNode:
			if n.Data == "br" {
				sb.WriteByte('\n')
				return
			}
			if n.Data == "a" {
				for _, a := range n.Attr {
					if a.Key == "href" && (strings.HasPrefix(a.Val, "http://") || strings.HasPrefix(a.Val, "https://") || strings.HasPrefix(a.Val, "magnet:")) {
						hrefs = append(hrefs, a.Val)
						break
					}
				}
			}
			if n.Data == "p" || n.Data == "div" || n.Data == "li" {
				if sb.Len() > 0 {
					sb.WriteByte('\n')
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(root)

	rawLines := strings.Split(sb.String(), "\n")
	cleaned := make([]string, 0, len(rawLines))
	for _, l := range rawLines {
		if t := strings.TrimSpace(l); t != "" {
			cleaned = append(cleaned, t)
		}
	}
	return strings.Join(cleaned, "\n"), hrefs
}

func extractPostTitle(text string) string {
	for _, line := range strings.Split(text, "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "http://") || strings.HasPrefix(t, "https://") {
			continue
		}
		for _, pfx := range []string{"名称：", "名称:", "片名：", "片名:", "标题：", "标题:", "资源：", "资源:", "软件：", "软件:", "游戏：", "游戏:"} {
			t = strings.TrimPrefix(t, pfx)
		}
		t = strings.TrimSpace(t)
		if t != "" {
			return truncateRunes(t, 96)
		}
	}
	return truncateRunes(strings.TrimSpace(text), 96)
}

func extractLinks(text string, hrefs []string, channel, postURL string, dt time.Time, includeDirect bool) []ResourceLink {
	combined := text
	if len(hrefs) > 0 {
		combined = text + "\n" + strings.Join(hrefs, "\n")
	}

	globalPwd := ""
	if m := rePwdExtract.FindStringSubmatch(text); len(m) > 1 {
		globalPwd = m[1]
	}

	seen := make(map[string]struct{})
	var out []ResourceLink

	for _, pat := range reCloudPatterns {
		for _, match := range pat.Re.FindAllString(combined, 12) {
			u := strings.TrimRight(match, ".,;:!?）)】]")
			key := strings.ToLower(u)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			pwd := extractNearbyPassword(text, u, globalPwd)
			out = append(out, ResourceLink{
				Type:     pat.Type,
				URL:      u,
				Password: pwd,
				Source:   "tg:" + channel,
				Channel:  channel,
				PostURL:  postURL,
				Datetime: dt,
			})
		}
	}

	if includeDirect {
		for _, match := range reGenericURL.FindAllString(combined, 10) {
			u := strings.TrimRight(match, ".,;:!?）)】]")
			lower := strings.ToLower(u)
			if strings.Contains(lower, "t.me/") || strings.Contains(lower, "telegram.me/") {
				continue
			}
			if _, ok := seen[lower]; ok {
				continue
			}
			seen[lower] = struct{}{}
			linkType := "direct"
			if strings.Contains(lower, "github.com/") || strings.Contains(lower, "gitlab.com/") {
				linkType = "github"
			} else if strings.HasSuffix(lower, ".apk") || strings.HasSuffix(lower, ".xapk") {
				linkType = "apk"
			}
			out = append(out, ResourceLink{
				Type:     linkType,
				URL:      u,
				Source:   "tg:" + channel,
				Channel:  channel,
				PostURL:  postURL,
				Datetime: dt,
			})
		}
	}

	return out
}

func extractNearbyPassword(text, rawURL, fallback string) string {
	if parsed, err := url.Parse(rawURL); err == nil {
		for _, k := range []string{"pwd", "password", "code"} {
			if v := parsed.Query().Get(k); v != "" {
				return v
			}
		}
	}
	if idx := strings.Index(text, rawURL); idx >= 0 {
		end := idx + len(rawURL) + 48
		if end > len(text) {
			end = len(text)
		}
		if m := rePwdExtract.FindStringSubmatch(text[idx:end]); len(m) > 1 {
			return m[1]
		}
	}
	return fallback
}
