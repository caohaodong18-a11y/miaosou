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
		{"123", regexp.MustCompile(`https?://(?:www\.)?(?:123pan|123684|123865|123912)\.com/s/[A-Za-z0-9_-]+`)},
		{"tianyi", regexp.MustCompile(`https?://cloud\.189\.cn/(?:t/[A-Za-z0-9_-]+|web/share\?code=[A-Za-z0-9_-]+)`)},
		{"xunlei", regexp.MustCompile(`https?://pan\.xunlei\.com/s/[A-Za-z0-9_-]+`)},
		{"mobile", regexp.MustCompile(`https?://caiyun\.139\.com/[A-Za-z0-9/?=&_-]+`)},
		{"pikpak", regexp.MustCompile(`https?://mypikpak\.com/s/[A-Za-z0-9_-]+`)},
		{"magnet", regexp.MustCompile(`magnet:\?xt=urn:btih:[A-Za-z0-9]{32,40}[^\s"'<>]*`)},
		{"ed2k", regexp.MustCompile(`ed2k://\|file\|[^\s"'<>]+`)},
	}
	reGenericURL  = regexp.MustCompile(`https?://[^\s"'<>()]+`)
	rePwdExtract  = regexp.MustCompile(`(?i)(?:提取码|访问码|密码|pwd|code)\s*[:：=]?\s*([A-Za-z0-9]{4,8})`)
	reBgImageURL  = regexp.MustCompile(`url\(['"]?(https?://[^'")]+)['"]?\)`)
	reHashtag     = regexp.MustCompile(`#([\p{L}\p{N}_]{2,24})`)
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

// ParseTGChannelHTMLWithCursor parses Telegram preview HTML and extracts the oldest message ID
// so callers can pass it as &before=<oldestID> to paginate deeper into channel history.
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

		// Preserve line breaks from <br>
		htmlText, _ := textNode.Html()
		plainText := htmlWithLineBreaks(htmlText, textNode.Text())
		if strings.TrimSpace(plainText) == "" {
			return true
		}

		var dt time.Time
		if timeStr, ok := sel.Find("time.time").First().Attr("datetime"); ok {
			if parsed, err := time.Parse(time.RFC3339, timeStr); err == nil {
				dt = parsed
			}
		}

		// Collect all hrefs inside the message text
		var hrefs []string
		textNode.Find("a[href]").Each(func(_ int, a *goquery.Selection) {
			if h, ok := a.Attr("href"); ok && strings.HasPrefix(h, "http") {
				hrefs = append(hrefs, h)
			}
		})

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

func htmlWithLineBreaks(rawHTML, fallback string) string {
	if rawHTML == "" {
		return strings.TrimSpace(fallback)
	}
	replacer := strings.NewReplacer("<br/>", "\n", "<br />", "\n", "<br>", "\n")
	s := replacer.Replace(rawHTML)
	doc, err := goquery.NewDocumentFromReader(strings.NewReader("<div>" + s + "</div>"))
	if err != nil {
		return strings.TrimSpace(fallback)
	}
	lines := strings.Split(doc.Text(), "\n")
	var cleaned []string
	for _, l := range lines {
		if t := strings.TrimSpace(l); t != "" {
			cleaned = append(cleaned, t)
		}
	}
	return strings.Join(cleaned, "\n")
}

func extractPostTitle(text string) string {
	for _, line := range strings.Split(text, "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "http://") || strings.HasPrefix(t, "https://") {
			continue
		}
		// Strip common leading prefixes like "名称：" / "资源："
		for _, pfx := range []string{"名称：", "名称:", "片名：", "片名:", "标题：", "标题:", "资源：", "资源:", "软件：", "软件:"} {
			t = strings.TrimPrefix(t, pfx)
		}
		t = strings.TrimSpace(t)
		if t != "" {
			return truncateRunes(t, 88)
		}
	}
	return truncateRunes(strings.TrimSpace(text), 88)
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
			} else if strings.HasSuffix(lower, ".apk") {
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
