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
	reContentImg   = regexp.MustCompile(`https?://[^\s"'<>]+\.(?:jpg|jpeg|png|webp)(?:\?[^\s"'<>]*)?`)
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

func extractFirstCoverImages(htmlBody string, featuredURL string) []string {
	var imgs []string
	if u := strings.TrimSpace(featuredURL); u != "" {
		imgs = append(imgs, u)
	}
	for _, m := range reContentImg.FindAllString(htmlBody, 6) {
		lower := strings.ToLower(m)
		if strings.Contains(lower, "emoji") || strings.Contains(lower, "gravatar") || strings.Contains(lower, "avatar") || strings.Contains(lower, "logo") || strings.Contains(lower, "icon") {
			continue
		}
		if !containsStr(imgs, m) {
			imgs = append(imgs, m)
			if len(imgs) >= 3 {
				break
			}
		}
	}
	return imgs
}

// SearchKnaben queries Knaben v1 meta-search JSON API (aggregates 1337x, TPB, RuTracker, TorrentGalaxy, Nyaa, etc.)
// with native pagination, category routing, seeders, exact byte size, and strict adult isolation.
func SearchKnaben(ctx context.Context, client *http.Client, keyword string, page int, adultMode AdultMode, category string) ([]RawItem, error) {
	if page <= 0 {
		page = 1
	}
	cat := NormalizeCategory(category)
	const pageSize = 24
	reqObj := map[string]any{
		"query":           keyword,
		"size":            pageSize,
		"from":            (page - 1) * pageSize,
		"order_by":        "seeders",
		"order_direction": "desc",
		"hide_unsafe":     false,
		"hide_xxx":        adultMode == AdultOff,
	}
	if adultMode == AdultOnly || IsAdultCategory(cat) {
		reqObj["categories"] = []int{5000000}
	} else {
		switch cat {
		case CatSoftware:
			reqObj["categories"] = []int{4000000}
		case CatGames:
			reqObj["categories"] = []int{4001000, 4002000}
		case CatVideo:
			reqObj["categories"] = []int{2000000, 3000000, 6000000}
		case CatBooks:
			reqObj["categories"] = []int{9000000}
		case CatAudio:
			reqObj["categories"] = []int{1000000}
		}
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
		catLower := strings.ToLower(h.Category)
		if strings.Contains(catLower, "xxx") {
			isAdult = true
		}
		if adultMode == AdultOff && isAdult {
			continue
		}
		if adultMode == AdultOnly && !isAdult {
			continue
		}

		// Strict post-filter on Knaben category taxonomy (4000000 PC includes 4001000 PC/Games)
		if cat == CatSoftware {
			hasGameID := false
			for _, cid := range h.CategoryId {
				if cid == 4001000 || cid == 4002000 || cid == 4003000 {
					hasGameID = true
					break
				}
			}
			if hasGameID || strings.Contains(catLower, "game") || strings.Contains(catLower, "movie") || strings.Contains(catLower, "tv") || strings.Contains(catLower, "audio") || strings.Contains(catLower, "book") {
				continue
			}
		} else if cat == CatGames {
			if strings.Contains(catLower, "movie") || strings.Contains(catLower, "tv") || strings.Contains(catLower, "audio") || strings.Contains(catLower, "book") {
				continue
			}
		} else if cat == CatAdultGames {
			if reSigAdultManga.MatchString(title) || reSigAdultJAV.MatchString(title) {
				continue
			}
		} else if cat == CatAdultJAV {
			if reSigAdultManga.MatchString(title) || reSigAdultGames.MatchString(title) {
				continue
			}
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
			Category:   cat,
			PostURL:    h.Details,
			Links:      links,
			Size:       sizeStr,
			Seeders:    h.Seeders,
			Datetime:   dt,
		})
	}
	return out, nil
}

// SearchSolidTorrents queries SolidTorrents v1 JSON API (verified live, fast structured JSON
// with infohash, exact byte size, seeders, and dedicated software/games/xxx/ebooks/audio categories).
func SearchSolidTorrents(ctx context.Context, client *http.Client, keyword string, page int, adultMode AdultMode, category string) ([]RawItem, error) {
	if page <= 0 {
		page = 1
	}
	cat := NormalizeCategory(category)
	stCat := "all"
	isAdultReq := adultMode == AdultOnly || IsAdultCategory(cat)
	if isAdultReq {
		stCat = "xxx"
	} else {
		switch cat {
		case CatSoftware:
			stCat = "software"
		case CatGames:
			stCat = "games"
		case CatVideo:
			stCat = "video"
		case CatBooks:
			stCat = "ebooks"
		case CatAudio:
			stCat = "audio"
		}
	}

	u := fmt.Sprintf("https://solidtorrents.to/api/v1/search?q=%s&category=%s&sort=seeders&page=%d",
		url.QueryEscape(keyword), url.QueryEscape(stCat), page)
	if adultMode != AdultOff || isAdultReq {
		u += "&fuv=yes"
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", DefaultUserAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("solidtorrents status %d", resp.StatusCode)
	}

	var parsed struct {
		Results []struct {
			ID          string `json:"id"`
			InfoHash    string `json:"infohash"`
			Title       string `json:"title"`
			Size        int64  `json:"size"`
			Category    int    `json:"category"`
			SubCategory int    `json:"subCategory"`
			Seeders     int    `json:"seeders"`
			Leechers    int    `json:"leechers"`
			CreatedAt   string `json:"createdAt"`
		} `json:"results"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&parsed); err != nil {
		return nil, err
	}

	out := make([]RawItem, 0, len(parsed.Results))
	for _, r := range parsed.Results {
		title := strings.TrimSpace(r.Title)
		if title == "" || strings.TrimSpace(r.InfoHash) == "" {
			continue
		}
		// SolidTorrents ignores category=xxx on some queries and mixes in regular games;
		// never blindly mark conventional items (e.g. FitGirl repacks) as adult!
		isAdult := r.Category == 8 || reSigAdultGeneral.MatchString(title) || reSigAdultJAV.MatchString(title) || reSigAdultGames.MatchString(title) || reSigAdultManga.MatchString(title)
		if reSigGamesStrong.MatchString(title) && r.Category != 8 && !reSigAdultGeneral.MatchString(title) && !reSigAdultGames.MatchString(title) {
			isAdult = false
		}
		if adultMode == AdultOff && isAdult {
			continue
		}
		if (adultMode == AdultOnly || IsAdultCategory(cat)) && !isAdult {
			continue
		}
		magnet := buildMagnetFromHash(r.InfoHash, title)
		detailURL := ""
		if r.ID != "" {
			detailURL = "https://solidtorrents.to/torrents/" + r.ID
		}
		links := []ResourceLink{{
			Type:    "magnet",
			URL:     magnet,
			Source:  "open:solidtorrents",
			PostURL: detailURL,
		}}
		if detailURL != "" {
			links = append(links, ResourceLink{
				Type:    "direct",
				URL:     detailURL,
				Source:  "open:solidtorrents",
				PostURL: detailURL,
			})
		}
		dt, _ := time.Parse(time.RFC3339, r.CreatedAt)
		sizeStr := formatByteSize(r.Size)
		snippet := strings.TrimSpace(fmt.Sprintf("SolidTorrents · %s · 做种 %d / 下载 %d", sizeStr, r.Seeders, r.Leechers))
		out = append(out, RawItem{
			Title:      title,
			Snippet:    snippet,
			Kind:       "pan",
			IsAdult:    isAdult,
			Channel:    "SolidTorrents",
			Source:     "open:solidtorrents",
			SourceSite: "SolidTorrents",
			Category:   cat,
			PostURL:    detailURL,
			Links:      links,
			Size:       sizeStr,
			Seeders:    r.Seeders,
			Datetime:   dt,
		})
	}
	return out, nil
}

// SearchNyaaRSS queries either Nyaa.si (conventional anime/games/software/books) or
// Sukebei.nyaa.si (strictly adult: hentai, 3D, doujinshi, JAV/FC2, eroge/galgame) with native pagination & category routing.
func SearchNyaaRSS(ctx context.Context, client *http.Client, keyword string, page int, sukebeiAdult bool, category string) ([]RawItem, error) {
	if page <= 0 {
		page = 1
	}
	cat := NormalizeCategory(category)
	host := "nyaa.si"
	siteLabel := "Nyaa"
	catParam := "0_0"
	if sukebeiAdult {
		host = "sukebei.nyaa.si"
		siteLabel = "Sukebei"
		switch cat {
		case CatAdultAnime:
			catParam = "1_1"
		case CatAdultGames:
			catParam = "1_3"
		case CatAdultManga:
			catParam = "1_4"
		case CatAdultJAV:
			catParam = "2_2"
		case CatAdultCosplay:
			catParam = "2_1"
		}
	} else {
		switch cat {
		case CatVideo:
			catParam = "1_0"
		case CatSoftware:
			catParam = "6_1"
		case CatGames:
			catParam = "6_2"
		case CatBooks:
			catParam = "3_0"
		case CatAudio:
			catParam = "2_0"
		}
	}
	u := fmt.Sprintf("https://%s/?page=rss&c=%s&q=%s&p=%d", host, catParam, url.QueryEscape(keyword), page)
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
		itemCat := cat
		if sukebeiAdult && (itemCat == CatAll || itemCat == "adult") {
			cl := strings.ToLower(it.Category)
			switch {
			case strings.Contains(cl, "game"):
				itemCat = CatAdultGames
			case strings.Contains(cl, "anime"):
				itemCat = CatAdultAnime
			case strings.Contains(cl, "manga") || strings.Contains(cl, "doujin"):
				itemCat = CatAdultManga
			case strings.Contains(cl, "video"):
				itemCat = CatAdultJAV
			case strings.Contains(cl, "picture") || strings.Contains(cl, "photo"):
				itemCat = CatAdultCosplay
			}
		}
		snippet := strings.TrimSpace(fmt.Sprintf("%s · %s · 做种 %d / 下载 %d", it.Category, it.Size, it.Seeders, it.Leechers))
		out = append(out, RawItem{
			Title:      title,
			Snippet:    snippet,
			Kind:       "pan",
			IsAdult:    sukebeiAdult,
			Channel:    siteLabel,
			Source:     "open:" + strings.ToLower(siteLabel) + ":" + catParam,
			SourceSite: siteLabel,
			Category:   itemCat,
			PostURL:    it.GUID,
			Links:      links,
			Size:       strings.TrimSpace(it.Size),
			Seeders:    it.Seeders,
			Datetime:   dt,
		})
	}
	return out, nil
}

// WPResourceSite describes a live-verified WordPress JSON API resource site.
type WPResourceSite struct {
	Label       string
	Host        string
	Category    string
	IsAdult     bool
	SnippetNote string
	TitleSuffix string
}

// SearchWPResource is a unified, zero-duplication fetcher for WordPress JSON APIs
// (FitGirl, DODI, SteamRIP, LiteAPKs, APKVision, GetIntoPC, RyuuGames, Otomi-Games, Jav.Guru).
// Uses `_fields` projection to slash payload bytes and extracts magnets, cloud mirrors, and cover images.
func SearchWPResource(ctx context.Context, client *http.Client, site WPResourceSite, keyword string, page int) ([]RawItem, error) {
	if page <= 0 {
		page = 1
	}
	u := fmt.Sprintf("https://%s/wp-json/wp/v2/posts?search=%s&per_page=10&page=%d&_fields=date,link,title,excerpt,content,_links&_embed=wp:featuredmedia",
		site.Host, url.QueryEscape(keyword), page)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", DefaultUserAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s status %d", site.Label, resp.StatusCode)
	}

	var posts []struct {
		Date     string `json:"date"`
		Link     string `json:"link"`
		Title    struct{ Rendered string } `json:"title"`
		Excerpt  struct{ Rendered string } `json:"excerpt"`
		Content  struct{ Rendered string } `json:"content"`
		Embedded struct {
			FeaturedMedia []struct {
				SourceURL string `json:"source_url"`
			} `json:"wp:featuredmedia"`
		} `json:"_embedded"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&posts); err != nil {
		return nil, err
	}

	out := make([]RawItem, 0, len(posts))
	srcKey := "open:" + strings.ToLower(strings.ReplaceAll(site.Label, " ", "_"))
	for _, p := range posts {
		title := html.UnescapeString(strings.TrimSpace(reHTMLStripper.ReplaceAllString(p.Title.Rendered, "")))
		if title == "" {
			continue
		}
		if site.Label == "FitGirl" && strings.Contains(strings.ToLower(title), "updates digest") {
			continue
		}

		// Extract magnet links + international/CN cloud mirrors embedded in post body
		var links []ResourceLink
		seenL := make(map[string]struct{})
		addLink := func(lt, lu string) {
			lu = strings.TrimSpace(html.UnescapeString(lu))
			if lu == "" {
				return
			}
			k := strings.ToLower(lu)
			if _, ok := seenL[k]; ok {
				return
			}
			seenL[k] = struct{}{}
			links = append(links, ResourceLink{
				Type:    lt,
				URL:     lu,
				Source:  srcKey,
				Channel: site.Label,
				PostURL: p.Link,
			})
		}

		for _, m := range reMagnetHref.FindAllString(p.Content.Rendered, 3) {
			addLink("magnet", m)
		}
		for _, pat := range reCloudPatterns {
			if pat.Type == "magnet" || pat.Type == "ed2k" {
				continue
			}
			for _, m := range pat.Re.FindAllString(p.Content.Rendered, 2) {
				addLink(pat.Type, m)
			}
		}
		if p.Link != "" {
			addLink("direct", p.Link)
		}

		featured := ""
		if len(p.Embedded.FeaturedMedia) > 0 {
			featured = p.Embedded.FeaturedMedia[0].SourceURL
		}
		images := extractFirstCoverImages(p.Content.Rendered, featured)

		sizeStr := ""
		if sm := reFitGirlSize.FindStringSubmatch(p.Content.Rendered); len(sm) >= 2 {
			sizeStr = strings.TrimSpace(reHTMLStripper.ReplaceAllString(sm[1], ""))
		}

		excerpt := strings.Join(strings.Fields(html.UnescapeString(reHTMLStripper.ReplaceAllString(p.Excerpt.Rendered, " "))), " ")
		snippet := site.SnippetNote
		if sizeStr != "" {
			snippet += " · " + sizeStr
		}
		if excerpt != "" {
			snippet += " — " + truncateRunes(excerpt, 150)
		}

		dt, _ := time.Parse("2006-01-02T15:04:05", p.Date)
		displayTitle := title
		if site.TitleSuffix != "" && !strings.Contains(strings.ToLower(title), strings.ToLower(site.Label)) {
			displayTitle += " " + site.TitleSuffix
		}

		out = append(out, RawItem{
			Title:      displayTitle,
			Snippet:    strings.TrimSpace(snippet),
			Kind:       "pan",
			IsAdult:    site.IsAdult,
			Channel:    site.Label,
			Source:     srcKey,
			SourceSite: site.Label,
			Category:   site.Category,
			PostURL:    p.Link,
			Links:      links,
			Images:     images,
			Size:       sizeStr,
			Datetime:   dt,
		})
	}
	return out, nil
}

// SearchFitGirl queries FitGirl Repacks official WordPress JSON API for PC cracked game repacks.
func SearchFitGirl(ctx context.Context, client *http.Client, keyword string, page int) ([]RawItem, error) {
	return SearchWPResource(ctx, client, WPResourceSite{
		Label:       "FitGirl",
		Host:        "fitgirl-repacks.site",
		Category:    CatGames,
		SnippetNote: "FitGirl 官方 PC 破解压制版",
		TitleSuffix: "[FitGirl Repack]",
	}, keyword, page)
}

// SearchWPGames queries WordPress JSON APIs of DODI Repacks or SteamRIP for PC cracked/pre-installed games.
func SearchWPGames(ctx context.Context, client *http.Client, siteLabel, baseHost, keyword string, page int) ([]RawItem, error) {
	return SearchWPResource(ctx, client, WPResourceSite{
		Label:       siteLabel,
		Host:        baseHost,
		Category:    CatGames,
		SnippetNote: siteLabel + " 官方 PC 破解游戏发布页",
	}, keyword, page)
}

// SearchItchNSFW queries itch.io's JSON catalog endpoint for 18+ indie adult games (SLG / RPGM / Ren'Py / VN).
func SearchItchNSFW(ctx context.Context, client *http.Client, keyword string, page int) ([]RawItem, error) {
	if page <= 0 {
		page = 1
	}
	u := fmt.Sprintf("https://itch.io/games/nsfw?q=%s&page=%d&format=json", url.QueryEscape(keyword), page)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", DefaultUserAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("itch nsfw status %d", resp.StatusCode)
	}

	var parsed struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&parsed); err != nil {
		return nil, err
	}
	if strings.TrimSpace(parsed.Content) == "" {
		return nil, nil
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader("<div>" + parsed.Content + "</div>"))
	if err != nil {
		return nil, err
	}

	var out []RawItem
	doc.Find(".game_cell").Each(func(_ int, cell *goquery.Selection) {
		if len(out) >= 16 {
			return
		}
		a := cell.Find(".game_title a.title").First()
		title := strings.TrimSpace(a.Text())
		href, _ := a.Attr("href")
		if title == "" || href == "" {
			return
		}
		desc := strings.TrimSpace(cell.Find(".game_text").First().Text())
		genre := strings.TrimSpace(cell.Find(".game_genre").First().Text())
		author := strings.TrimSpace(cell.Find(".game_author a").First().Text())
		price := strings.TrimSpace(cell.Find(".price_value").First().Text())

		imgURL, _ := cell.Find(".game_thumb img").First().Attr("data-lazy_src")
		if imgURL == "" {
			imgURL, _ = cell.Find(".game_thumb img").First().Attr("src")
		}
		var images []string
		if strings.HasPrefix(imgURL, "http") {
			images = []string{imgURL}
		}

		var meta []string
		meta = append(meta, "Itch.io 18+ 独立黄油")
		if genre != "" {
			meta = append(meta, genre)
		}
		if author != "" {
			meta = append(meta, "by "+author)
		}
		if price != "" {
			meta = append(meta, price)
		} else {
			meta = append(meta, "免费/Free")
		}
		snippet := strings.Join(meta, " · ")
		if desc != "" {
			snippet += " — " + desc
		}

		out = append(out, RawItem{
			Title:      title,
			Snippet:    snippet,
			Kind:       "post",
			IsAdult:    true,
			Channel:    "Itch.io",
			Source:     "open:itch_nsfw",
			SourceSite: "Itch.io 18+",
			Category:   CatAdultGames,
			PostURL:    href,
			Images:     images,
			Links:      []ResourceLink{{Type: "direct", URL: href, Source: "open:itch_nsfw", PostURL: href}},
			Datetime:   time.Now(),
		})
	})
	return out, nil
}

// SearchJavDB queries JavDB search HTML (fast, zero-CF, returns JAV codes, covers, ratings & release dates).
func SearchJavDB(ctx context.Context, client *http.Client, keyword string, page int) ([]RawItem, error) {
	if page <= 0 {
		page = 1
	}
	u := fmt.Sprintf("https://javdb.com/search?q=%s&f=all&page=%d", url.QueryEscape(keyword), page)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", DefaultUserAgent)
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,ja;q=0.8")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("javdb status %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}

	var out []RawItem
	doc.Find(".movie-list .item").Each(func(_ int, sel *goquery.Selection) {
		if len(out) >= 18 {
			return
		}
		a := sel.Find("a.box").First()
		href, _ := a.Attr("href")
		code := strings.TrimSpace(sel.Find(".video-title strong").First().Text())
		fullTitle := strings.TrimSpace(sel.Find(".video-title").First().Text())
		if fullTitle == "" {
			fullTitle, _ = a.Attr("title")
		}
		if fullTitle == "" || href == "" {
			return
		}
		detailURL := href
		if strings.HasPrefix(href, "/") {
			detailURL = "https://javdb.com" + href
		}
		imgURL, _ := sel.Find("img").First().Attr("src")
		if imgURL == "" || strings.Contains(imgURL, "logo") {
			if ds, ok := sel.Find("img").First().Attr("data-src"); ok && ds != "" {
				imgURL = ds
			}
		}
		var images []string
		if strings.HasPrefix(imgURL, "http") {
			images = []string{imgURL}
		}

		metaText := strings.Join(strings.Fields(sel.Find(".meta").First().Text()), " ")
		scoreText := strings.Join(strings.Fields(sel.Find(".score .value").First().Text()), " ")
		var tags []string
		sel.Find(".tags .tag").Each(func(_ int, t *goquery.Selection) {
			if txt := strings.TrimSpace(t.Text()); txt != "" {
				tags = append(tags, txt)
			}
		})

		dt, _ := time.Parse("2006-01-02", metaText)
		snippetParts := []string{"JavDB"}
		if code != "" {
			snippetParts = append(snippetParts, code)
		}
		if scoreText != "" {
			snippetParts = append(snippetParts, "评分 "+scoreText)
		}
		if len(tags) > 0 {
			snippetParts = append(snippetParts, strings.Join(tags, "/"))
		}
		if metaText != "" {
			snippetParts = append(snippetParts, metaText)
		}

		out = append(out, RawItem{
			Title:      fullTitle,
			Snippet:    strings.Join(snippetParts, " · "),
			Kind:       "post",
			IsAdult:    true,
			Channel:    "JavDB",
			Source:     "open:javdb",
			SourceSite: "JavDB",
			Category:   CatAdultJAV,
			PostURL:    detailURL,
			Images:     images,
			Tags:       tags,
			Links:      []ResourceLink{{Type: "direct", URL: detailURL, Source: "open:javdb", PostURL: detailURL}},
			Datetime:   dt,
		})
	})
	return out, nil
}

// SearchMikanRSS queries Mikan Project RSS (top Chinese anime/bangumi torrent source, ~900ms).
func SearchMikanRSS(ctx context.Context, client *http.Client, keyword string) ([]RawItem, error) {
	u := fmt.Sprintf("https://mikanani.me/RSS/Search?searchstr=%s", url.QueryEscape(keyword))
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
		return nil, fmt.Errorf("mikan status %d", resp.StatusCode)
	}

	type mikanEnclosure struct {
		URL    string `xml:"url,attr"`
		Length int64  `xml:"length,attr"`
	}
	type mikanItem struct {
		Title       string         `xml:"title"`
		Link        string         `xml:"link"`
		Description string         `xml:"description"`
		Enclosure   mikanEnclosure `xml:"enclosure"`
		Torrent     struct {
			PubDate       string `xml:"pubDate"`
			ContentLength int64  `xml:"contentLength"`
		} `xml:"torrent"`
	}
	type mikanFeed struct {
		Items []mikanItem `xml:"channel>item"`
	}

	var feed mikanFeed
	if err := xml.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&feed); err != nil {
		return nil, err
	}

	limit := len(feed.Items)
	if limit > 20 {
		limit = 20
	}
	out := make([]RawItem, 0, limit)
	for _, it := range feed.Items[:limit] {
		title := strings.TrimSpace(it.Title)
		if title == "" {
			continue
		}
		var links []ResourceLink
		// Derive magnet directly from Mikan torrent hash filename when available
		if idx := strings.LastIndex(it.Enclosure.URL, "/"); idx >= 0 {
			fn := strings.TrimSuffix(it.Enclosure.URL[idx+1:], ".torrent")
			if len(fn) == 40 {
				links = append(links, ResourceLink{
					Type:    "magnet",
					URL:     buildMagnetFromHash(fn, title),
					Source:  "open:mikan",
					PostURL: it.Link,
				})
			}
		}
		if it.Enclosure.URL != "" {
			links = append(links, ResourceLink{
				Type:    "direct",
				URL:     it.Enclosure.URL,
				Source:  "open:mikan",
				PostURL: it.Link,
			})
		}
		if len(links) == 0 {
			continue
		}
		szBytes := it.Torrent.ContentLength
		if szBytes <= 0 {
			szBytes = it.Enclosure.Length
		}
		sizeStr := formatByteSize(szBytes)
		dt, _ := time.Parse("2006-01-02T15:04:05.999", it.Torrent.PubDate)
		if dt.IsZero() {
			dt, _ = time.Parse(time.RFC3339, it.Torrent.PubDate)
		}
		snippet := "蜜柑计划 Mikan 中文番剧字幕组"
		if sizeStr != "" {
			snippet += " · " + sizeStr
		}
		out = append(out, RawItem{
			Title:      title,
			Snippet:    snippet,
			Kind:       "pan",
			IsAdult:    false,
			Channel:    "Mikan",
			Source:     "open:mikan",
			SourceSite: "Mikan",
			Category:   CatVideo,
			PostURL:    it.Link,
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
	u := fmt.Sprintf("https://api.github.com/search/repositories?q=%s&sort=stars&per_page=10&page=%d", url.QueryEscape(keyword), page)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "MiaoSou/2.0")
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
			Category:   CatSoftware,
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

// SearchRutor queries Rutor.info (Russian open cracked games & software torrent index) with category & pagination.
// rutorCat: 0 = All, 8 = Games, 9 = Software (Cracked PC Apps & Tools).
func SearchRutor(ctx context.Context, client *http.Client, keyword string, page int, rutorCat ...int) ([]RawItem, error) {
	if page <= 0 {
		page = 1
	}
	catID := 0
	itemCat := CatAll
	srcSuffix := "all"
	if len(rutorCat) > 0 && rutorCat[0] > 0 {
		catID = rutorCat[0]
		switch catID {
		case 9:
			itemCat = CatSoftware
			srcSuffix = "soft"
		case 8:
			itemCat = CatGames
			srcSuffix = "games"
		}
	}
	u := fmt.Sprintf("https://rutor.info/search/%d/%d/000/2/%s", page-1, catID, url.PathEscape(keyword))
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
			Snippet:    fmt.Sprintf("Rutor 俄区破解 · %s · 做种 %d", sizeStr, seeders),
			Kind:       "pan",
			IsAdult:    false,
			Channel:    "Rutor",
			Source:     "open:rutor:" + srcSuffix,
			SourceSite: "Rutor",
			Category:   itemCat,
			PostURL:    detailURL,
			Links: []ResourceLink{{
				Type:    "magnet",
				URL:     magnet,
				Source:  "open:rutor:" + srcSuffix,
				PostURL: detailURL,
			}},
			Size:     sizeStr,
			Seeders:  seeders,
			Datetime: time.Now(),
		})
	})
	return out, nil
}

// SearchFDroid queries F-Droid open-source Android app catalog API.
func SearchFDroid(ctx context.Context, client *http.Client, keyword string) ([]RawItem, error) {
	u := fmt.Sprintf("https://search.f-droid.org/api/search_apps?q=%s", url.QueryEscape(keyword))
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
		return nil, fmt.Errorf("fdroid status %d", resp.StatusCode)
	}
	var parsed struct {
		Apps []struct {
			Name    string `json:"name"`
			Summary string `json:"summary"`
			URL     string `json:"url"`
			Icon    string `json:"icon"`
		} `json:"apps"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 512<<10)).Decode(&parsed); err != nil {
		return nil, err
	}
	limit := len(parsed.Apps)
	if limit > 8 {
		limit = 8
	}
	out := make([]RawItem, 0, limit)
	for _, a := range parsed.Apps[:limit] {
		if a.Name == "" || a.URL == "" {
			continue
		}
		var imgs []string
		if a.Icon != "" {
			imgs = []string{a.Icon}
		}
		out = append(out, RawItem{
			Title:      a.Name + " [F-Droid APK]",
			Snippet:    strings.TrimSpace(a.Summary),
			Kind:       "post",
			IsAdult:    false,
			Channel:    "F-Droid",
			Source:     "open:fdroid",
			SourceSite: "F-Droid",
			Category:   CatSoftware,
			PostURL:    a.URL,
			Images:     imgs,
			Links:      []ResourceLink{{Type: "direct", URL: a.URL, Source: "open:fdroid", PostURL: a.URL}},
			Datetime:   time.Now(),
		})
	}
	return out, nil
}

// SearchKemonoFamily queries Kemono.cr (Patreon/Fanbox/Fantia/SubscribeStar adult games, 3D & art)
// or Coomer.st (OnlyFans/Fansly/CandFans cosplay & gravure packs) via their shared v1 JSON API.
func SearchKemonoFamily(ctx context.Context, client *http.Client, host, siteLabel, category, keyword string, page int) ([]RawItem, error) {
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * 50
	u := fmt.Sprintf("https://%s/api/v1/posts?q=%s&o=%d", host, url.QueryEscape(keyword), offset)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", DefaultUserAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s status %d", siteLabel, resp.StatusCode)
	}

	type kFile struct {
		Name string `json:"name"`
		Path string `json:"path"`
	}
	var parsed struct {
		Posts []struct {
			ID          string  `json:"id"`
			User        string  `json:"user"`
			Service     string  `json:"service"`
			Title       string  `json:"title"`
			Substring   string  `json:"substring"`
			Published   string  `json:"published"`
			File        kFile   `json:"file"`
			Attachments []kFile `json:"attachments"`
		} `json:"posts"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&parsed); err != nil {
		return nil, err
	}

	limit := len(parsed.Posts)
	if limit > 18 {
		limit = 18
	}
	srcKey := "open:" + strings.ToLower(siteLabel)
	out := make([]RawItem, 0, limit)
	for _, p := range parsed.Posts[:limit] {
		title := strings.TrimSpace(p.Title)
		if title == "" {
			continue
		}
		postURL := fmt.Sprintf("https://%s/%s/user/%s/post/%s", host, p.Service, p.User, p.ID)
		var images []string
		isImgPath := func(fp string) bool {
			fl := strings.ToLower(fp)
			return strings.HasSuffix(fl, ".jpg") || strings.HasSuffix(fl, ".jpeg") || strings.HasSuffix(fl, ".png") || strings.HasSuffix(fl, ".webp")
		}
		if p.File.Path != "" && isImgPath(p.File.Path) {
			images = append(images, fmt.Sprintf("https://img.%s/thumbnail/data%s", host, p.File.Path))
		}
		var links []ResourceLink
		links = append(links, ResourceLink{
			Type:    "direct",
			URL:     postURL,
			Source:  srcKey,
			Channel: siteLabel,
			PostURL: postURL,
		})
		for _, att := range p.Attachments {
			if att.Path == "" {
				continue
			}
			if isImgPath(att.Path) && len(images) < 3 {
				images = append(images, fmt.Sprintf("https://img.%s/thumbnail/data%s", host, att.Path))
			} else if len(links) < 4 {
				links = append(links, ResourceLink{
					Type:    "direct",
					URL:     fmt.Sprintf("https://%s/data%s", host, att.Path),
					Source:  srcKey,
					Channel: siteLabel,
					PostURL: postURL,
				})
			}
		}

		cleanSub := strings.Join(strings.Fields(html.UnescapeString(reHTMLStripper.ReplaceAllString(p.Substring, " "))), " ")
		snippet := fmt.Sprintf("%s (%s) · 附件 %d", siteLabel, strings.ToUpper(p.Service), len(p.Attachments))
		if cleanSub != "" {
			snippet += " — " + truncateRunes(cleanSub, 140)
		}
		dt, _ := time.Parse("2006-01-02T15:04:05", p.Published)
		out = append(out, RawItem{
			Title:      title,
			Snippet:    snippet,
			Kind:       "post",
			IsAdult:    true,
			Channel:    siteLabel,
			Source:     srcKey,
			SourceSite: siteLabel,
			Category:   category,
			PostURL:    postURL,
			Images:     images,
			Links:      links,
			Datetime:   dt,
		})
	}
	return out, nil
}

// SearchNHentaiMirror queries nhentai.to (live, zero-CF doujinshi/manga catalog with HD covers & pagination).
func SearchNHentaiMirror(ctx context.Context, client *http.Client, keyword string, page int) ([]RawItem, error) {
	if page <= 0 {
		page = 1
	}
	u := fmt.Sprintf("https://nhentai.to/search?q=%s&page=%d", url.QueryEscape(keyword), page)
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
		return nil, fmt.Errorf("nhentai status %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}

	var out []RawItem
	doc.Find(".gallery a.cover").Each(func(_ int, a *goquery.Selection) {
		if len(out) >= 20 {
			return
		}
		href, _ := a.Attr("href")
		title := strings.TrimSpace(a.Find(".caption").First().Text())
		if href == "" || title == "" {
			return
		}
		detailURL := href
		if strings.HasPrefix(href, "/") {
			detailURL = "https://nhentai.to" + href
		}
		imgURL, _ := a.Find("img").First().Attr("data-src")
		if imgURL == "" {
			imgURL, _ = a.Find("img").First().Attr("src")
		}
		var imgs []string
		if strings.HasPrefix(imgURL, "http") {
			imgs = []string{imgURL}
		}
		out = append(out, RawItem{
			Title:      title,
			Snippet:    "NHentai 同人本子 / 汉化漫画",
			Kind:       "post",
			IsAdult:    true,
			Channel:    "NHentai",
			Source:     "open:nhentai",
			SourceSite: "NHentai",
			Category:   CatAdultManga,
			PostURL:    detailURL,
			Images:     imgs,
			Links:      []ResourceLink{{Type: "direct", URL: detailURL, Source: "open:nhentai", PostURL: detailURL}},
			Datetime:   time.Now(),
		})
	})
	return out, nil
}

// SearchRule34Video queries Rule34Video (top 3D Hentai / Blender NSFW / SFM animation hub with covers).
func SearchRule34Video(ctx context.Context, client *http.Client, keyword string, page int) ([]RawItem, error) {
	if page <= 0 {
		page = 1
	}
	u := fmt.Sprintf("https://rule34video.com/search/%s/?mode=async&function=get_block&block_id=custom_list_videos_videos_list_search&from_videos=%d",
		url.PathEscape(keyword), page)
	if page == 1 {
		u = fmt.Sprintf("https://rule34video.com/search/%s/", url.PathEscape(keyword))
	}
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
		return nil, fmt.Errorf("rule34video status %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}

	var out []RawItem
	doc.Find(".item.thumb").Each(func(_ int, sel *goquery.Selection) {
		if len(out) >= 18 {
			return
		}
		a := sel.Find("a.th").First()
		href, _ := a.Attr("href")
		title, _ := a.Attr("title")
		title = strings.TrimSpace(title)
		if title == "" {
			title = strings.TrimSpace(sel.Find(".title").First().Text())
		}
		if href == "" || title == "" {
			return
		}
		imgURL, _ := sel.Find("img.thumb").First().Attr("data-original")
		if imgURL == "" {
			imgURL, _ = sel.Find("img.thumb").First().Attr("src")
		}
		var imgs []string
		if strings.HasPrefix(imgURL, "http") {
			imgs = []string{imgURL}
		}
		dur := strings.TrimSpace(sel.Find(".time").First().Text())
		snippet := "Rule34Video 3D 同人动画 / Blender NSFW"
		if dur != "" {
			snippet += " · 时长 " + dur
		}
		out = append(out, RawItem{
			Title:      title,
			Snippet:    snippet,
			Kind:       "post",
			IsAdult:    true,
			Channel:    "Rule34Video",
			Source:     "open:rule34video",
			SourceSite: "Rule34Video",
			Category:   CatAdultAnime,
			PostURL:    href,
			Images:     imgs,
			Links:      []ResourceLink{{Type: "direct", URL: href, Source: "open:rule34video", PostURL: href}},
			Datetime:   time.Now(),
		})
	})
	return out, nil
}
