package miaosou

import (
	"crypto/sha1"
	"encoding/hex"
	"math"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	reBracketTag = regexp.MustCompile(`[\[【（(][^\]】）)]{1,18}[\]】）)]`)
	reQualityTag = regexp.MustCompile(`(?i)\b(4k|2160p|1080p|720p|hdr|dv|remux|web-dl|webrip|x265|x264|hevc|aac|flac|hires|apk|mod|vip|full|latest|v\d+(\.\d+)*)\b`)
	reNonWord    = regexp.MustCompile(`[^\p{L}\p{N}]+`)
	reNonSoftVid = regexp.MustCompile(`(?i)(\bS\d{2}E\d{2}\b|第\d+集|\b(bluray|remux|web-dl|webrip|bdrip|dvdrip)\b|双语字幕|中文字幕|国语中字|短剧全集)`)
	reNonSoftGam = regexp.MustCompile(`(?i)(\b(fitgirl|dodi|elamigos|steamrip|switch\s*(nsp|xci|nsz)|ps4\s*fpkg|ps5\s*pkg)\b|单机游戏|学习版|免安装中文版)`)
)

// FilterConfig holds user-defined and built-in purification rules.
type FilterConfig struct {
	AdultMode       AdultMode
	BlockedChannels map[string]struct{}
	BlockedWords    []string
	BlockedRegexes  []*regexp.Regexp
}

// NewFilterConfig compiles channel blacklists, literal keywords, and optional /regex/ rules.
func NewFilterConfig(adultMode AdultMode, blockedChannels, blockedKeywords []string) *FilterConfig {
	if adultMode == "" {
		adultMode = AdultOff
	}
	chMap := make(map[string]struct{}, len(blockedChannels))
	for _, ch := range blockedChannels {
		c := normalizeChannelName(ch)
		if c != "" {
			chMap[c] = struct{}{}
		}
	}
	words := make([]string, 0, len(DefaultAdKeywords)+len(blockedKeywords))
	for _, w := range DefaultAdKeywords {
		words = append(words, strings.ToLower(w))
	}
	var regexes []*regexp.Regexp
	for _, raw := range blockedKeywords {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		if len(s) >= 2 && strings.HasPrefix(s, "/") && strings.HasSuffix(s, "/") {
			if re, err := regexp.Compile("(?i)" + s[1:len(s)-1]); err == nil {
				regexes = append(regexes, re)
				continue
			}
		}
		words = append(words, strings.ToLower(s))
	}
	return &FilterConfig{
		AdultMode:       adultMode,
		BlockedChannels: chMap,
		BlockedWords:    words,
		BlockedRegexes:  regexes,
	}
}

func normalizeChannelName(ch string) string {
	s := strings.TrimSpace(strings.ToLower(ch))
	s = strings.TrimPrefix(s, "@")
	s = strings.TrimPrefix(s, "https://t.me/s/")
	s = strings.TrimPrefix(s, "https://t.me/")
	s = strings.TrimPrefix(s, "t.me/s/")
	s = strings.TrimPrefix(s, "t.me/")
	if idx := strings.IndexByte(s, '/'); idx >= 0 {
		s = s[:idx]
	}
	return strings.TrimSpace(s)
}

// Allow checks whether an item satisfies adult isolation, channel blacklist, and ad/keyword rules.
func (f *FilterConfig) Allow(item RawItem) bool {
	switch f.AdultMode {
	case AdultOff:
		if item.IsAdult {
			return false
		}
	case AdultOnly:
		if !item.IsAdult {
			return false
		}
	case AdultMixed:
	}

	if ch := normalizeChannelName(item.Channel); ch != "" {
		if _, blocked := f.BlockedChannels[ch]; blocked {
			return false
		}
	}

	combined := strings.ToLower(item.Title + "\n" + item.Snippet)
	for _, w := range f.BlockedWords {
		if w != "" && strings.Contains(combined, w) {
			return false
		}
	}
	for _, re := range f.BlockedRegexes {
		if re.MatchString(combined) {
			return false
		}
	}
	return true
}

// NormalizeGroupKey computes a canonical folding key so identical resources posted
// across multiple channels collapse into a single FoldedCard.
func NormalizeGroupKey(kind, title string, links []ResourceLink) string {
	clean := strings.TrimSpace(title)
	clean = reBracketTag.ReplaceAllString(clean, " ")
	clean = reQualityTag.ReplaceAllString(clean, " ")
	clean = strings.ToLower(reNonWord.ReplaceAllString(clean, ""))

	runes := []rune(clean)
	if len(runes) >= 4 {
		if len(runes) > 36 {
			runes = runes[:36]
		}
		return kind + ":" + string(runes)
	}
	if len(links) > 0 && links[0].URL != "" {
		return kind + ":url:" + strings.ToLower(strings.TrimRight(links[0].URL, "/"))
	}
	return kind + ":raw:" + strings.ToLower(strings.TrimSpace(title))
}

func stableCardID(groupKey string) string {
	sum := sha1.Sum([]byte(groupKey))
	return hex.EncodeToString(sum[:8])
}

// AggregatorOptions configures strict relevance filtering, seen-item exclusion, and sort order.
type AggregatorOptions struct {
	Keyword     string
	AltKeywords []string // translated foreign keywords (en/ja/ru) also accepted by relevance matcher
	Category    string   // optional category guard ("software" | "games" | "video" | ...)
	StrictMatch bool
	SortBy      string // "relevance" | "newest" | "sources"
	SeenIDs     []string
	SeenURLs    []string
}

// FoldingAggregator incrementally filters, deduplicates, folds, and ranks incoming RawItems.
type FoldingAggregator struct {
	mu          sync.Mutex
	keyword     string
	kwTerms     []string
	altKeywords []string
	altTerms    []string
	category    string
	strictMatch bool
	sortBy      string
	filter      *FilterConfig
	seenIDs     map[string]struct{}
	seenURLs    map[string]struct{}
	cards       map[string]*FoldedCard
	linkSet     map[string]map[string]struct{}
	chanSet     map[string]map[string]struct{}
	srcSet      map[string]map[string]struct{}
	rawCnt      int
	skippedSeen int
}

// NewFoldingAggregator creates a thread-safe streaming folder.
func NewFoldingAggregator(filter *FilterConfig, keyword ...string) *FoldingAggregator {
	kw := ""
	if len(keyword) > 0 {
		kw = keyword[0]
	}
	return NewFoldingAggregatorWithOptions(filter, AggregatorOptions{
		Keyword:     kw,
		StrictMatch: false,
		SortBy:      "relevance",
	})
}

// NewFoldingAggregatorWithOptions creates a folder with strict relevance, seen exclusion, and sorting.
func NewFoldingAggregatorWithOptions(filter *FilterConfig, opts AggregatorOptions) *FoldingAggregator {
	kw := strings.ToLower(strings.TrimSpace(opts.Keyword))
	var terms []string
	if kw != "" {
		for _, p := range strings.Fields(kw) {
			if p != "" {
				terms = append(terms, p)
			}
		}
	}
	var altKws, altTerms []string
	for _, ak := range opts.AltKeywords {
		a := strings.ToLower(strings.TrimSpace(ak))
		if a == "" || a == kw {
			continue
		}
		altKws = append(altKws, a)
		for _, p := range strings.Fields(a) {
			if len([]rune(p)) >= 2 {
				altTerms = append(altTerms, p)
			}
		}
	}
	seenIDMap := make(map[string]struct{}, len(opts.SeenIDs))
	for _, id := range opts.SeenIDs {
		if s := strings.TrimSpace(id); s != "" {
			seenIDMap[s] = struct{}{}
		}
	}
	seenURLMap := make(map[string]struct{}, len(opts.SeenURLs))
	for _, u := range opts.SeenURLs {
		if s := strings.ToLower(strings.TrimRight(strings.TrimSpace(u), "/")); s != "" {
			seenURLMap[s] = struct{}{}
		}
	}
	sortBy := opts.SortBy
	if sortBy == "" {
		sortBy = "relevance"
	}
	return &FoldingAggregator{
		keyword:     kw,
		kwTerms:     terms,
		altKeywords: altKws,
		altTerms:    altTerms,
		category:    strings.ToLower(strings.TrimSpace(opts.Category)),
		strictMatch: opts.StrictMatch,
		sortBy:      sortBy,
		filter:      filter,
		seenIDs:     seenIDMap,
		seenURLs:    seenURLMap,
		cards:       make(map[string]*FoldedCard, 64),
		linkSet:     make(map[string]map[string]struct{}, 64),
		chanSet:     make(map[string]map[string]struct{}, 64),
		srcSet:      make(map[string]map[string]struct{}, 64),
	}
}

func (a *FoldingAggregator) matchesKeyword(title, snippet string) bool {
	if a.keyword == "" {
		return true
	}
	blob := strings.ToLower(title + "\n" + snippet)
	if strings.Contains(blob, a.keyword) {
		return true
	}
	for _, ak := range a.altKeywords {
		if strings.Contains(blob, ak) {
			return true
		}
	}
	if len(a.kwTerms) > 1 {
		for _, t := range a.kwTerms {
			if len([]rune(t)) >= 2 && strings.Contains(blob, t) {
				return true
			}
		}
	}
	for _, t := range a.altTerms {
		if len([]rune(t)) >= 3 && strings.Contains(blob, t) {
			return true
		}
	}
	return false
}

// Ingest processes a batch of RawItems and returns only newly created or updated unseen cards.
func (a *FoldingAggregator) Ingest(items []RawItem) []FoldedCard {
	a.mu.Lock()
	defer a.mu.Unlock()

	dirtyKeys := make(map[string]struct{}, len(items))
	for _, item := range items {
		if !a.filter.Allow(item) {
			continue
		}
		title := strings.TrimSpace(item.Title)
		if title == "" {
			title = firstLine(item.Snippet)
		}
		if title == "" {
			continue
		}
		kind := item.Kind
		if kind == "" {
			if len(item.Links) > 0 {
				kind = "pan"
			} else {
				kind = "post"
			}
		}

		// Strict relevance filter (skip off-topic fallback posts except in discover mode)
		if a.strictMatch && kind != "channel" && !a.matchesKeyword(title, item.Snippet) {
			continue
		}
		// Category sanity guard: drop obvious movie/TV/game noise when Software category is requested
		if a.category == "software" {
			if reNonSoftVid.MatchString(title) || reNonSoftGam.MatchString(title) {
				continue
			}
		} else if a.category == "games" {
			if reNonSoftVid.MatchString(title) {
				continue
			}
		}

		groupKey := NormalizeGroupKey(kind, title, item.Links)
		cardID := stableCardID(groupKey)

		// Exclude already-seen cards from previous deep-digging pages
		if _, alreadySeen := a.seenIDs[cardID]; alreadySeen {
			a.skippedSeen++
			continue
		}

		// Filter out URLs already seen on previous pages; if all links were already seen for a pan card, skip it
		filteredLinks := item.Links
		if len(a.seenURLs) > 0 && len(item.Links) > 0 {
			unseenLinks := make([]ResourceLink, 0, len(item.Links))
			for _, lk := range item.Links {
				norm := strings.ToLower(strings.TrimRight(strings.TrimSpace(lk.URL), "/"))
				if _, seen := a.seenURLs[norm]; !seen {
					unseenLinks = append(unseenLinks, lk)
				}
			}
			if kind == "pan" && len(unseenLinks) == 0 {
				a.skippedSeen++
				continue
			}
			filteredLinks = unseenLinks
		}

		a.rawCnt++
		card, exists := a.cards[groupKey]
		if !exists {
			site := strings.TrimSpace(item.SourceSite)
			if site == "" && strings.HasPrefix(item.Source, "tg:") {
				site = "TG"
			}
			card = &FoldedCard{
				ID:             cardID,
				GroupKey:       groupKey,
				Title:          title,
				Snippet:        truncateRunes(strings.TrimSpace(item.Snippet), 260),
				Lang:           DetectTextLang(title + " " + truncateRunes(item.Snippet, 100)),
				Kind:           kind,
				IsAdult:        item.IsAdult,
				PrimaryChannel: item.Channel,
				SourceSite:     site,
				Category:       item.Category,
				Size:           item.Size,
				Seeders:        item.Seeders,
				Badges:         ExtractSmartBadges(title, item.Snippet),
				PostURL:        item.PostURL,
				Datetime:       item.Datetime,
				DiscoveredChan: item.DiscoveredChan,
			}
			a.cards[groupKey] = card
			a.linkSet[groupKey] = make(map[string]struct{})
			a.chanSet[groupKey] = make(map[string]struct{})
			a.srcSet[groupKey] = make(map[string]struct{})
		} else {
			if len([]rune(card.Snippet)) < len([]rune(item.Snippet)) && len([]rune(card.Snippet)) < 60 {
				card.Snippet = truncateRunes(strings.TrimSpace(item.Snippet), 260)
			}
			if item.Datetime.After(card.Datetime) {
				card.Datetime = item.Datetime
			}
			if card.PostURL == "" && item.PostURL != "" {
				card.PostURL = item.PostURL
			}
			if card.DiscoveredChan == "" && item.DiscoveredChan != "" {
				card.DiscoveredChan = item.DiscoveredChan
			}
			if item.IsAdult {
				card.IsAdult = true
			}
			if card.Size == "" && item.Size != "" {
				card.Size = item.Size
			}
			if item.Seeders > card.Seeders {
				card.Seeders = item.Seeders
			}
			if card.SourceSite == "" && item.SourceSite != "" {
				card.SourceSite = item.SourceSite
			}
		}

		if ch := strings.TrimSpace(item.Channel); ch != "" {
			if _, ok := a.chanSet[groupKey][ch]; !ok {
				a.chanSet[groupKey][ch] = struct{}{}
				card.Channels = append(card.Channels, ch)
				if card.PrimaryChannel == "" {
					card.PrimaryChannel = ch
				}
			}
		}
		if src := strings.TrimSpace(item.Source); src != "" {
			if _, ok := a.srcSet[groupKey][src]; !ok {
				a.srcSet[groupKey][src] = struct{}{}
				card.Sources = append(card.Sources, src)
			}
		}
		for _, img := range item.Images {
			if img != "" && len(card.Images) < 4 && !containsStr(card.Images, img) {
				card.Images = append(card.Images, img)
			}
		}
		for _, tag := range item.Tags {
			if tag != "" && len(card.Tags) < 6 && !containsStr(card.Tags, tag) {
				card.Tags = append(card.Tags, tag)
			}
		}
		for _, lk := range filteredLinks {
			u := strings.TrimSpace(lk.URL)
			if u == "" {
				continue
			}
			normURL := strings.ToLower(strings.TrimRight(u, "/"))
			if _, ok := a.linkSet[groupKey][normURL]; ok {
				if lk.Password != "" {
					for i := range card.Links {
						if strings.ToLower(strings.TrimRight(card.Links[i].URL, "/")) == normURL && card.Links[i].Password == "" {
							card.Links[i].Password = lk.Password
						}
					}
				}
				continue
			}
			a.linkSet[groupKey][normURL] = struct{}{}
			card.Links = append(card.Links, lk)
		}

		card.SourceCount = maxInt(len(card.Sources), len(card.Channels))
		if card.SourceCount == 0 {
			card.SourceCount = 1
		}
		card.CloudTypes = collectCloudTypes(card.Links)
		card.Score = computeCardScore(card, a.keyword, a.kwTerms, a.altKeywords, a.altTerms)
		dirtyKeys[groupKey] = struct{}{}
	}

	out := make([]FoldedCard, 0, len(dirtyKeys))
	for k := range dirtyKeys {
		out = append(out, *a.cards[k])
	}
	sortCards(out, a.sortBy)
	return out
}

func sortCards(cards []FoldedCard, sortBy string) {
	sort.Slice(cards, func(i, j int) bool {
		switch sortBy {
		case "newest":
			if !cards[i].Datetime.Equal(cards[j].Datetime) {
				return cards[i].Datetime.After(cards[j].Datetime)
			}
			return cards[i].Score > cards[j].Score
		case "seeders":
			if cards[i].Seeders != cards[j].Seeders {
				return cards[i].Seeders > cards[j].Seeders
			}
			return cards[i].Score > cards[j].Score
		case "sources":
			if cards[i].SourceCount != cards[j].SourceCount {
				return cards[i].SourceCount > cards[j].SourceCount
			}
			if len(cards[i].Links) != len(cards[j].Links) {
				return len(cards[i].Links) > len(cards[j].Links)
			}
			return cards[i].Score > cards[j].Score
		default:
			if cards[i].Score != cards[j].Score {
				return cards[i].Score > cards[j].Score
			}
			return cards[i].Datetime.After(cards[j].Datetime)
		}
	})
}

// Stats returns (totalRawAccepted, totalFoldedCards, skippedSeenCount).
func (a *FoldingAggregator) Stats() (int, int, int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.rawCnt, len(a.cards), a.skippedSeen
}

func computeCardScore(c *FoldedCard, kw string, terms []string, altKws []string, altTerms []string) float64 {
	score := float64(c.SourceCount)*12.0 + float64(len(c.Links))*4.0 + float64(len(c.CloudTypes))*3.0
	if kw != "" {
		titleLower := strings.ToLower(c.Title)
		snipLower := strings.ToLower(c.Snippet)
		hitTitle := strings.Contains(titleLower, kw)
		hitSnip := strings.Contains(snipLower, kw)
		if !hitTitle {
			for _, ak := range altKws {
				if strings.Contains(titleLower, ak) {
					hitTitle = true
					break
				}
			}
		}
		if !hitTitle && !hitSnip {
			for _, ak := range altKws {
				if strings.Contains(snipLower, ak) {
					hitSnip = true
					break
				}
			}
		}
		switch {
		case hitTitle:
			score += 65.0
		case hitSnip:
			score += 35.0
		default:
			matched := 0
			for _, t := range terms {
				if strings.Contains(titleLower, t) || strings.Contains(snipLower, t) {
					matched++
				}
			}
			for _, t := range altTerms {
				if strings.Contains(titleLower, t) || strings.Contains(snipLower, t) {
					matched++
				}
			}
			if matched > 0 {
				score += float64(matched) * 18.0
			} else {
				score -= 25.0
			}
		}
	}
	if len(c.Images) > 0 {
		score += 2.0
	}
	if c.Seeders > 0 {
		score += math.Min(28.0, math.Log1p(float64(c.Seeders))*5.0)
	}
	if !c.Datetime.IsZero() {
		ageDays := time.Since(c.Datetime).Hours() / 24.0
		if ageDays < 0 {
			ageDays = 0
		}
		score += 20.0 / (1.0 + math.Log1p(ageDays))
	}
	return math.Round(score*100) / 100
}

func collectCloudTypes(links []ResourceLink) []string {
	seen := make(map[string]struct{}, len(links))
	out := make([]string, 0, len(links))
	for _, l := range links {
		t := strings.TrimSpace(l.Type)
		if t == "" {
			t = "direct"
		}
		if _, ok := seen[t]; !ok {
			seen[t] = struct{}{}
			out = append(out, t)
		}
	}
	sort.Strings(out)
	return out
}

func containsStr(slice []string, target string) bool {
	for _, s := range slice {
		if s == target {
			return true
		}
	}
	return false
}

func firstLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		if t := strings.TrimSpace(line); t != "" {
			return truncateRunes(t, 80)
		}
	}
	return ""
}

func truncateRunes(s string, maxLen int) string {
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	return string(r[:maxLen]) + "…"
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
