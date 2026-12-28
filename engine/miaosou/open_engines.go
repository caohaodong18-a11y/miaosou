package miaosou

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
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
	reMagnetHref   = regexp.MustCompile(`magnet:\?xt=urn:btih:[A-Za-z0-9]{32,40}[^"'<\s]*`)
	reFitGirlSize  = regexp.MustCompile(`(?i)Repack\s+Size:\s*([^<\n]{2,40})`)
	reHTMLStripper = regexp.MustCompile(`<[^>]+>`)
)

func formatByteSize(b int64) string {
	if b <= 0 {
		return ""
	}
	const (
		kb = 1024.0
		mb = kb * 1024
		gb = mb * 1024
		tb = gb * 1024
	)
	f := float64(b)
	switch {
	case f >= tb:
		return fmt.Sprintf("%.2f TB", f/tb)
	case f >= gb:
		return fmt.Sprintf("%.2f GB", f/gb)
	case f >= mb:
		return fmt.Sprintf("%.1f MB", f/mb)
	default:
		return fmt.Sprintf("%.0f KB", f/kb)
	}
}

func buildMagnetFromHash(hash, title string) string {
	h := strings.TrimSpace(hash)
	if h == "" {
		return ""
	}
	return fmt.Sprintf("magnet:?xt=urn:btih:%s&dn=%s", h, url.QueryEscape(title))
}

// SearchKnaben queries Knaben v1 meta-search JSON API (aggregates 1337x, TPB, RuTracker, TorrentGalaxy, Nyaa, etc.)
// with native pagination, seeders, exact byte size, and strict adult isolation.
func SearchKnaben(ctx context.Context, client *http.Client, keyword string, page int, adultMode AdultMode) ([]RawItem, error) {
	if page <= 0 {
		page = 1
	}
	const pageSize = 22
	reqObj := map[string]any{
		"query":           keyword,
		"size":            pageSize,
		"from":            (page - 1) * pageSize,
		"order_by":        "seeders",
		"order_direction": "desc",
		"hide_unsafe":     false,
		"hide_xxx":        adultMode == AdultOff,
	}
	if adultMode == AdultOnly {
		reqObj["categories"] = []int{5000000}
	}
	payload, _ := json.Marshal(reqObj)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.knaben.org/v1", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", DefaultUserAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("knaben status %d", resp.StatusCode)
	}

	var parsed struct {
		Hits []struct {
			Title        string `json:"title"`
			Bytes        int64  `json:"bytes"`
			Seeders      int    `json:"seeders"`
			Peers        int    `json:"peers"`
			CachedOrigin string `json:"cachedOrigin"`
			Category     string `json:"category"`
			CategoryId   []int  `json:"categoryId"`
			Date         string `json:"date"`
			Details      string `json:"details"`
			Hash         string `json:"hash"`
			MagnetUrl    string `json:"magnetUrl"`
		} `json:"hits"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&parsed); err != nil {
		return nil, err
	}

	out := make([]RawItem, 0, len(parsed.Hits))
	for _, h := range parsed.Hits {
		title := strings.TrimSpace(h.Title)
		if title == "" {
			continue
		}
		isAdult := adultMode == AdultOnly
		for _, cid := range h.CategoryId {
			if cid >= 5000000 && cid < 6000000 {
				isAdult = true
				break
			}
		}
		if strings.Contains(strings.ToLower(h.Category), "xxx") {
			isAdult = true
		}
		if adultMode == AdultOff && isAdult {
			continue
		}
		if adultMode == AdultOnly && !isAdult {
			continue
		}

		magnet := strings.TrimSpace(h.MagnetUrl)
		if magnet == "" {
			magnet = buildMagnetFromHash(h.Hash, title)
		}
		var links []ResourceLink
		if magnet != "" {
			links = append(links, ResourceLink{
				Type:    "magnet",
				URL:     magnet,
				Source:  "knaben:" + h.CachedOrigin,
				PostURL: h.Details,
			})
		}
		if h.Details != "" {
			links = append(links, ResourceLink{
				Type:    "direct",
				URL:     h.Details,
				Source:  "knaben:" + h.CachedOrigin,
				PostURL: h.Details,
			})
		}
		if len(links) == 0 {
			continue
		}

		dt, _ := time.Parse(time.RFC3339, h.Date)
		origin := strings.TrimSpace(h.CachedOrigin)
		if origin == "" {
			origin = "Knaben"
		}
		sizeStr := formatByteSize(h.Bytes)
		snippet := strings.TrimSpace(fmt.Sprintf("%s · %s · 做种 %d / 节点 %d", h.Category, sizeStr, h.Seeders, h.Peers))
		out = append(out, RawItem{
			Title:      title,
			Snippet:    snippet,
			Kind:       "pan",
			IsAdult:    isAdult,
			Channel:    origin,
			Source:     "open:knaben:" + origin,
			SourceSite: origin,
			PostURL:    h.Details,
			Links:      links,
			Size:       sizeStr,
			Seeders:    h.Seeders,
			Datetime:   dt,
		})
	}
	return out, nil
}

// SearchNyaaRSS queries either Nyaa.si (conventional anime/games/software/books) or
// Sukebei.nyaa.si (strictly adult: hentai, 3D, doujinshi, JAV/FC2, eroge/galgame) with native pagination.
func SearchNyaaRSS(ctx context.Context, client *http.Client, keyword string, page int, sukebeiAdult bool) ([]RawItem, error) {
	if page <= 0 {
		page = 1
	}
	host := "nyaa.si"
	siteLabel := "Nyaa"
	if sukebeiAdult {
		host = "sukebei.nyaa.si"
		siteLabel = "Sukebei"
	}
	u := fmt.Sprintf("https://%s/?page=rss&q=%s&p=%d", host, url.QueryEscape(keyword), page)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", DefaultUserAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s rss status %d", siteLabel, resp.StatusCode)
	}

	type nyaaItem struct {
		Title    string `xml:"title"`
		Link     string `xml:"link"`
		GUID     string `xml:"guid"`
		PubDate  string `xml:"pubDate"`
		Seeders  int    `xml:"seeders"`
		Leechers int    `xml:"leechers"`
		InfoHash string `xml:"infoHash"`
		Category string `xml:"category"`
		Size     string `xml:"size"`
	}
	type nyaaFeed struct {
		Items []nyaaItem `xml:"channel>item"`
	}

	var feed nyaaFeed
	if err := xml.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&feed); err != nil {
		return nil, err
	}

	limit := len(feed.Items)
	if limit > 25 {
		limit = 25
	}
	out := make([]RawItem, 0, limit)
	for _, it := range feed.Items[:limit] {
		title := strings.TrimSpace(it.Title)
		if title == "" {
			continue
		}
		magnet := buildMagnetFromHash(it.InfoHash, title)
		var links []ResourceLink
		if magnet != "" {
			links = append(links, ResourceLink{
				Type:    "magnet",
				URL:     magnet,
				Source:  "open:" + strings.ToLower(siteLabel),
				PostURL: it.GUID,
			})
		}
		if it.Link != "" {
			links = append(links, ResourceLink{
				Type:    "direct",
				URL:     it.Link,
				Source:  "open:" + strings.ToLower(siteLabel),
				PostURL: it.GUID,
			})
		}
		if len(links) == 0 {
			continue
		}
		dt, _ := time.Parse(time.RFC1123Z, it.PubDate)
		if dt.IsZero() {
			dt, _ = time.Parse(time.RFC1123, it.PubDate)
		}
		snippet := strings.TrimSpace(fmt.Sprintf("%s · %s · 做种 %d / 下载 %d", it.Category, it.Size, it.Seeders, it.Leechers))
		out = append(out, RawItem{
			Title:      title,
			Snippet:    snippet,
			Kind:       "pan",
			IsAdult:    sukebeiAdult,
			Channel:    siteLabel,
			Source:     "open:" + strings.ToLower(siteLabel),
			SourceSite: siteLabel,
			PostURL:    it.GUID,
			Links:      links,
			Size:       strings.TrimSpace(it.Size),
			Seeders:    it.Seeders,
			Datetime:   dt,
		})
	}
	return out, nil
}

// SearchFitGirl queries FitGirl Repacks official WordPress JSON API for PC cracked game repacks.
func SearchFitGirl(ctx context.Context, client *http.Client, keyword string, page int) ([]RawItem, error) {
	if page <= 0 {
		page = 1
	}
	u := fmt.Sprintf("https://fitgirl-repacks.site/wp-json/wp/v2/posts?search=%s&per_page=8&page=%d", url.QueryEscape(keyword), page)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", DefaultUserAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fitgirl status %d", resp.StatusCode)
	}

	var posts []struct {
		Date    string `json:"date"`
		Link    string `json:"link"`
		Title   struct{ Rendered string } `json:"title"`
		Content struct{ Rendered string } `json:"content"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&posts); err != nil {
		return nil, err
	}

	var out []RawItem
	for _, p := range posts {
		title := html.UnescapeString(strings.TrimSpace(reHTMLStripper.ReplaceAllString(p.Title.Rendered, "")))
		if title == "" || strings.Contains(strings.ToLower(title), "updates digest") {
			continue
		}
		magnets := reMagnetHref.FindAllString(p.Content.Rendered, 2)
		var links []ResourceLink
		for _, m := range magnets {
			links = append(links, ResourceLink{
				Type:    "magnet",
				URL:     html.UnescapeString(m),
				Source:  "open:fitgirl",
				PostURL: p.Link,
			})
		}
		if p.Link != "" {
			links = append(links, ResourceLink{
				Type:    "direct",
				URL:     p.Link,
				Source:  "open:fitgirl",
				PostURL: p.Link,
			})
		}
		sizeStr := ""
		if sm := reFitGirlSize.FindStringSubmatch(p.Content.Rendered); len(sm) >= 2 {
			sizeStr = strings.TrimSpace(reHTMLStripper.ReplaceAllString(sm[1], ""))
		}
		dt, _ := time.Parse("2006-01-02T15:04:05", p.Date)
		snippet := "FitGirl 官方 PC 破解压制版"
		if sizeStr != "" {
			snippet += " · 压缩体积 " + sizeStr
		}
		out = append(out, RawItem{
			Title:      title + " [FitGirl Repack]",
			Snippet:    snippet,
			Kind:       "pan",
			IsAdult:    false,
			Channel:    "FitGirl",
			Source:     "open:fitgirl",
			SourceSite: "FitGirl",
			PostURL:    p.Link,
			Links:      links,
			Size:       sizeStr,
			Datetime:   dt,
		})
	}
	return out, nil
}

// SearchGitHubRepos queries GitHub public search API for open-source apps, tools, APKs, and scripts.
func SearchGitHubRepos(ctx context.Context, client *http.Client, keyword string, page int) ([]RawItem, error) {
	if page <= 0 {
		page = 1
	}
	u := fmt.Sprintf("https://api.github.com/search/repositories?q=%s&sort=stars&per_page=8&page=%d", url.QueryEscape(keyword), page)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "MiaoSou/1.4")
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github status %d", resp.StatusCode)
	}

	var parsed struct {
		Items []struct {
			FullName    string   `json:"full_name"`
			HTMLURL     string   `json:"html_url"`
			Description string   `json:"description"`
			Stars       int      `json:"stargazers_count"`
			Language    string   `json:"language"`
			UpdatedAt   string   `json:"updated_at"`
			Topics      []string `json:"topics"`
		} `json:"items"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&parsed); err != nil {
		return nil, err
	}

	out := make([]RawItem, 0, len(parsed.Items))
	for _, repo := range parsed.Items {
		dt, _ := time.Parse(time.RFC3339, repo.UpdatedAt)
		desc := strings.TrimSpace(repo.Description)
		if desc == "" {
			desc = "GitHub 开源项目"
		}
		meta := fmt.Sprintf("★ %d", repo.Stars)
		if repo.Language != "" {
			meta += " · " + repo.Language
		}
		out = append(out, RawItem{
			Title:      repo.FullName,
			Snippet:    meta + " — " + desc,
			Kind:       "post",
			IsAdult:    false,
			Channel:    "GitHub",
			Source:     "open:github",
			SourceSite: "GitHub",
			PostURL:    repo.HTMLURL,
			Links: []ResourceLink{
				{Type: "github", URL: repo.HTMLURL, Source: "open:github", PostURL: repo.HTMLURL},
				{Type: "github", URL: repo.HTMLURL + "/releases", Source: "open:github", PostURL: repo.HTMLURL},
			},
			Tags:     repo.Topics,
			Seeders:  repo.Stars,
			Datetime: dt,
		})
	}
	return out, nil
}

// SearchRutor queries Rutor.info (Russian open cracked games & software torrent index) with pagination.
func SearchRutor(ctx context.Context, client *http.Client, keyword string, page int) ([]RawItem, error) {
	if page <= 0 {
		page = 1
	}
	// Rutor URL: /search/<page0>/0/000/2/<query>  (2 = sort by seeders desc)
	u := fmt.Sprintf("https://rutor.info/search/%d/0/000/2/%s", page-1, url.PathEscape(keyword))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", DefaultUserAgent)
	req.Header.Set("Accept-Language", "ru-RU,ru;q=0.9,en;q=0.8")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("rutor status %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}

	var out []RawItem
	doc.Find("#index table tr.gai, #index table tr.tum").Each(func(_ int, tr *goquery.Selection) {
		if len(out) >= 18 {
			return
		}
		tds := tr.Find("td")
		if tds.Length() < 4 {
			return
		}
		nameCell := tds.Eq(1)
		magnet, _ := nameCell.Find("a[href^='magnet:']").First().Attr("href")
		titleLink := nameCell.Find("a[href^='/torrent/']").First()
		title := strings.TrimSpace(titleLink.Text())
		href, _ := titleLink.Attr("href")
		if title == "" || magnet == "" {
			return
		}
		detailURL := ""
		if href != "" {
			detailURL = "https://rutor.info" + href
		}
		sizeStr := strings.TrimSpace(tds.Eq(tds.Length() - 2).Text())
		seedStr := strings.TrimSpace(tds.Eq(tds.Length() - 1).Find(".green").First().Text())
		seeders, _ := strconv.Atoi(strings.TrimSpace(seedStr))

		out = append(out, RawItem{
			Title:      title,
			Snippet:    fmt.Sprintf("Rutor 俄区资源 · %s · 做种 %d", sizeStr, seeders),
			Kind:       "pan",
			IsAdult:    false,
			Channel:    "Rutor",
			Source:     "open:rutor",
			SourceSite: "Rutor",
			PostURL:    detailURL,
			Links: []ResourceLink{{
				Type:    "magnet",
				URL:     magnet,
				Source:  "open:rutor",
				PostURL: detailURL,
			}},
			Size:     sizeStr,
			Seeders:  seeders,
			Datetime: time.Now(),
		})
	})
	return out, nil
}
