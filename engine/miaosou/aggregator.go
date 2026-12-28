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
	// 1. Strict tri-state adult isolation invariant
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
		// allow both
	}

	// 2. Channel blacklist
	if ch := normalizeChannelName(item.Channel); ch != "" {
		if _, blocked := f.BlockedChannels[ch]; blocked {
			return false
		}
	}

	// 3. Built-in ad filter + user custom keywords/regexes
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

	// Keep key bounded and deterministic; fallback to primary link URL if title is too short.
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

// FoldingAggregator incrementally filters, deduplicates, folds, and ranks incoming RawItems.
type FoldingAggregator struct {
	mu      sync.Mutex
	keyword string
	kwTerms []string
	filter  *FilterConfig
	cards   map[string]*FoldedCard
	linkSet map[string]map[string]struct{} // groupKey -> set of normalized URLs
	chanSet map[string]map[string]struct{} // groupKey -> set of channels
	srcSet  map[string]map[string]struct{} // groupKey -> set of sources
	rawCnt  int
}

// NewFoldingAggregator creates a thread-safe streaming folder.
func NewFoldingAggregator(filter *FilterConfig, keyword ...string) *FoldingAggregator {
	kw := ""
	if len(keyword) > 0 {
		kw = strings.ToLower(strings.TrimSpace(keyword[0]))
	}
	var terms []string
	if kw != "" {
		for _, p := range strings.Fields(kw) {
			if p != "" {
				terms = append(terms, p)
			}
		}
	}
	return &FoldingAggregator{
		keyword: kw,
		kwTerms: terms,
		filter:  filter,
		cards:   make(map[string]*FoldedCard, 64),
		linkSet: make(map[string]map[string]struct{}, 64),
		chanSet: make(map[string]map[string]struct{}, 64),
		srcSet:  make(map[string]map[string]struct{}, 64),
	}
}

// Ingest processes a batch of RawItems and returns only the cards that were created or updated.
func (a *FoldingAggregator) Ingest(items []RawItem) []FoldedCard {
	a.mu.Lock()
	defer a.mu.Unlock()

	dirtyKeys := make(map[string]struct{}, len(items))
	for _, item := range items {
		if !a.filter.Allow(item) {
			continue
		}
		a.rawCnt++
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

		groupKey := NormalizeGroupKey(kind, title, item.Links)
		card, exists := a.cards[groupKey]
		if !exists {
			card = &FoldedCard{
				ID:             stableCardID(groupKey),
				GroupKey:       groupKey,
				Title:          title,
				Snippet:        truncateRunes(strings.TrimSpace(item.Snippet), 260),
				Kind:           kind,
				IsAdult:        item.IsAdult,
				PrimaryChannel: item.Channel,
				PostURL:        item.PostURL,
				Datetime:       item.Datetime,
				DiscoveredChan: item.DiscoveredChan,
			}
			a.cards[groupKey] = card
			a.linkSet[groupKey] = make(map[string]struct{})
			a.chanSet[groupKey] = make(map[string]struct{})
			a.srcSet[groupKey] = make(map[string]struct{})
		} else {
			// Keep richer title/snippet and newer timestamp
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
		for _, lk := range item.Links {
			u := strings.TrimSpace(lk.URL)
			if u == "" {
				continue
			}
			normURL := strings.ToLower(strings.TrimRight(u, "/"))
			if _, ok := a.linkSet[groupKey][normURL]; ok {
				// Upgrade password if newly discovered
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
		card.Score = computeCardScore(card, a.keyword, a.kwTerms)
		dirtyKeys[groupKey] = struct{}{}
	}

	out := make([]FoldedCard, 0, len(dirtyKeys))
	for k := range dirtyKeys {
		out = append(out, *a.cards[k])
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Datetime.After(out[j].Datetime)
	})
	return out
}

// Stats returns (totalRawAccepted, totalFoldedCards).
func (a *FoldingAggregator) Stats() (int, int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.rawCnt, len(a.cards)
}

func computeCardScore(c *FoldedCard, kw string, terms []string) float64 {
	// Reward keyword relevance strongly so exact hits always float to the top
	score := float64(c.SourceCount)*12.0 + float64(len(c.Links))*4.0 + float64(len(c.CloudTypes))*3.0
	if kw != "" {
		titleLower := strings.ToLower(c.Title)
		snipLower := strings.ToLower(c.Snippet)
		switch {
		case strings.Contains(titleLower, kw):
			score += 65.0
		case strings.Contains(snipLower, kw):
			score += 35.0
		default:
			matched := 0
			for _, t := range terms {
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
