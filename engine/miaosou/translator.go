package miaosou

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"
)

// TranslatorConfig configures the two-tier translation engine:
//   - Primary:  OpenAI-compatible LLM (domain-aware, non-machine-like)
//   - Fallback: Zero-config free translation with resource-scene glossary protection
type TranslatorConfig struct {
	Mode    string `json:"mode,omitempty"`     // "auto" (default) | "llm" | "free" | "off"
	BaseURL string `json:"base_url,omitempty"` // e.g. "https://api.siliconflow.cn/v1"
	APIKey  string `json:"api_key,omitempty"`
	Model   string `json:"model,omitempty"` // e.g. "Qwen/Qwen2.5-7B-Instruct"
}

func (c TranslatorConfig) hasLLM() bool {
	return strings.TrimSpace(c.BaseURL) != "" && strings.TrimSpace(c.APIKey) != "" && strings.TrimSpace(c.Model) != ""
}

func (c TranslatorConfig) effectiveMode() string {
	m := strings.ToLower(strings.TrimSpace(c.Mode))
	switch m {
	case "off", "llm", "free":
		return m
	default:
		if c.hasLLM() {
			return "llm"
		}
		return "free"
	}
}

// Supported multi-language search codes.
var validSearchLangs = map[string]string{
	"en": "English",
	"ja": "Japanese",
	"ru": "Russian",
}

// NormalizeSearchLangs filters and deduplicates requested foreign search languages.
func NormalizeSearchLangs(langs []string) []string {
	seen := make(map[string]struct{}, len(langs))
	out := make([]string, 0, len(langs))
	for _, l := range langs {
		code := strings.ToLower(strings.TrimSpace(l))
		if _, ok := validSearchLangs[code]; !ok {
			continue
		}
		if _, dup := seen[code]; dup {
			continue
		}
		seen[code] = struct{}{}
		out = append(out, code)
	}
	return out
}

// In-memory translation caches so pagination (Page 2/3/4) costs 0 tokens and 0 ms.
var (
	transCacheMu    sync.RWMutex
	queryTransCache = make(map[string]map[string]string)
	cardTransCache  = make(map[string]cachedCardTrans)
)

type cachedCardTrans struct {
	TitleZh      string
	SnippetZh    string
	TranslatedBy string
}

// DetectTextLang classifies a piece of text as "zh", "ja", "ru", or "en".
// Japanese titles frequently mix many Kanji with only 1-2 Hiragana/Katakana characters;
// Hiragana never appears in Simplified Chinese, so even 1 Hiragana or 2 Katakana reliably indicates Japanese.
func DetectTextLang(text string) string {
	var hira, kata, cjk, cyr, lat int
	for _, r := range text {
		switch {
		case (r >= 0x3040 && r <= 0x309F):
			hira++
		case (r >= 0x30A0 && r <= 0x30FF):
			kata++
		case (r >= 0x4E00 && r <= 0x9FFF):
			cjk++
		case (r >= 0x0400 && r <= 0x04FF):
			cyr++
		case unicode.IsLetter(r) && r < 0x0250:
			lat++
		}
	}
	if hira >= 1 || kata >= 2 {
		return "ja"
	}
	if cyr >= 3 {
		return "ru"
	}
	if cjk >= 4 && cjk*2 >= lat {
		return "zh"
	}
	if lat >= 3 {
		return "en"
	}
	if cjk > 0 {
		return "zh"
	}
	return "en"
}

// NeedsChineseTranslation returns true when a card's title is predominantly non-Chinese.
// Importantly, it evaluates the title independently first so Chinese metadata injected into
// open-engine snippets (e.g. "做种 42 / 同人黄油") never tricks short foreign titles into being skipped.
func NeedsChineseTranslation(title, snippet string) bool {
	t := strings.TrimSpace(title)
	if t != "" {
		lang := DetectTextLang(t)
		if lang != "zh" {
			return true
		}
		// Title is Chinese — only translate if snippet is clearly foreign
		return snippet != "" && DetectTextLang(truncateRunes(snippet, 120)) != "zh"
	}
	if snippet != "" {
		return DetectTextLang(truncateRunes(snippet, 120)) != "zh"
	}
	return false
}

// Curated resource-community glossary for free fallback (focused on cracks, adult games & adult media).
var zhGlossaryByLang = map[string]map[string]string{
	"en": {
		"破解版": "cracked", "破解": "crack", "学习版": "repack", "免安装": "portable",
		"绿色版": "portable", "直装版": "pre-activated", "激活工具": "activator", "注册机": "keygen",
		"去广告": "mod apk", "解锁版": "pro unlocked mod", "安卓": "android", "软件": "software",
		"单机游戏": "pc game", "主机游戏": "console game", "汉化": "chinese", "补丁": "patch",
		"无修正": "uncensored", "无码": "uncensored", "里番": "hentai", "同人志": "doujinshi",
		"本子": "doujinshi", "黄油": "eroge", "绅士游戏": "adult game", "拔作": "nukige",
		"小黄油": "h-game", "同人游戏": "doujin game", "韩漫": "pornhwa", "写真": "gravure",
		"福利姬": "cosplay nsfw", "福利": "nsfw", "步兵": "uncensored", "中文字幕": "chinese sub", "磁力": "magnet",
	},
	"ja": {
		"破解版": "クラック", "破解": "クラック", "安卓": "Android", "软件": "ソフト",
		"单机游戏": "PCゲーム", "无修正": "無修正", "无码": "無修正", "里番": "エロアニメ",
		"同人志": "同人誌", "本子": "同人誌", "黄油": "エロゲ", "绅士游戏": "エロゲ",
		"同人游戏": "同人ゲーム", "拔作": "抜きゲー", "韩漫": "韓国エロ漫画",
		"写真": "グラビア", "步兵": "無修正", "中文字幕": "中国語字幕",
	},
	"ru": {
		"破解版": "взлом", "破解": "кряк", "学习版": "репак", "绿色版": "portable",
		"去广告": "мод apk", "解锁版": "pro мод", "安卓": "андроид", "软件": "программы",
		"单机游戏": "игры пк", "游戏": "игры", "无修正": "без цензуры", "里番": "хентай",
		"同人志": "додзинси", "黄油": "хентай игры", "绅士游戏": "игры 18+",
	},
}

// Terms protected from mangling during free fallback translation.
var reProtectedTerm = regexp.MustCompile(`(?i)\b(FitGirl|DODI|ElAmigos|RUNE|TENOKE|EMPRESS|SKIDROW|CODEX|ReVanced|Magisk|LSPosed|PikPak|GitHub|NSP|XCI|NSZ|FPKG|PKG|APK|XAPK|IPA|Mod|Repack|Portable|Pre-?Activated|Crack|Patch|Keygen|Uncensored|Hentai|Doujinshi|Galgame|Eroge|Nukige|RPGM|Ren'?Py|F95zone|DLsite|JAV|FC2-PPV-\d+|(?:RJ|VJ|BJ)\d{6,8}|[A-Z]{2,6}-\d{3,5}|v\d+(?:\.\d+){1,3}|4K|2160p|1080p|720p|HEVC|x265|x264|HDR|FLAC)\b`)

// TranslateQuery translates a search keyword into each requested target language ("en", "ja", "ru").
func TranslateQuery(ctx context.Context, client *http.Client, cfg TranslatorConfig, kw string, langs []string) map[string]string {
	langs = NormalizeSearchLangs(langs)
	kw = strings.TrimSpace(kw)
	if kw == "" || len(langs) == 0 {
		return nil
	}
	mode := cfg.effectiveMode()
	if mode == "off" {
		return nil
	}
	// Pure JAV / DLsite codes don't need translation — they are universal identifiers across languages!
	if reQueryJAVCode.MatchString(kw) && !hasCJK(kw) {
		return nil
	}
	if reQueryDLsiteCode.MatchString(kw) && !hasCJK(kw) {
		return nil
	}

	cacheKey := fmt.Sprintf("%s|%s|%s|%s", mode, cfg.Model, strings.ToLower(kw), strings.Join(langs, ","))
	transCacheMu.RLock()
	if cached, ok := queryTransCache[cacheKey]; ok {
		transCacheMu.RUnlock()
		cp := make(map[string]string, len(cached))
		for k, v := range cached {
			cp[k] = v
		}
		return cp
	}
	transCacheMu.RUnlock()

	var result map[string]string
	var err error

	if mode == "llm" && cfg.hasLLM() {
		result, err = translateQueryLLM(ctx, client, cfg, kw, langs)
	}
	if len(result) == 0 || err != nil {
		if mode != "llm" || cfg.Mode == "" || cfg.Mode == "auto" {
			result = translateQueryFree(ctx, client, kw, langs)
		}
	}

	cleaned := make(map[string]string, len(result))
	for _, lang := range langs {
		val := strings.TrimSpace(result[lang])
		if val != "" && !strings.EqualFold(val, kw) {
			cleaned[lang] = val
		}
	}

	if len(cleaned) > 0 {
		transCacheMu.Lock()
		if len(queryTransCache) > 512 {
			queryTransCache = make(map[string]map[string]string)
		}
		queryTransCache[cacheKey] = cleaned
		transCacheMu.Unlock()
	}
	return cleaned
}

// ApplyCachedCardTranslations synchronously populates TitleZh/SnippetZh for cards already in cache
// (0 ms, zero network I/O) and returns the subset of cards that still need async translation.
func ApplyCachedCardTranslations(cfg TranslatorConfig, cards []FoldedCard) ([]FoldedCard, []FoldedCard) {
	if len(cards) == 0 || cfg.effectiveMode() == "off" {
		return cards, nil
	}
	mode := cfg.effectiveMode()
	out := make([]FoldedCard, len(cards))
	copy(out, cards)
	var need []FoldedCard

	transCacheMu.RLock()
	for i := range out {
		if out[i].TitleZh != "" || !NeedsChineseTranslation(out[i].Title, out[i].Snippet) {
			continue
		}
		ck := cardCacheKey(mode, cfg.Model, out[i].Title, out[i].Snippet)
		if cached, ok := cardTransCache[ck]; ok {
			out[i].TitleZh = cached.TitleZh
			out[i].SnippetZh = cached.SnippetZh
			out[i].TranslatedBy = cached.TranslatedBy
		} else {
			need = append(need, out[i])
		}
	}
	transCacheMu.RUnlock()
	return out, need
}

// AsyncMicroBatchTranslator decouples card streaming from translation latency.
// Incoming foreign cards are coalesced into micro-batches and dispatched across a bounded
// concurrent worker pool (4 parallel batches) so 100+ cards finish translating in ~1-2s
// while original cards still stream to the UI in <300ms.
type AsyncMicroBatchTranslator struct {
	ctx       context.Context
	cancel    context.CancelFunc
	client    *http.Client
	cfg       TranslatorConfig
	onPatches func(patches []CardTranslationPatch, updatedCards []FoldedCard)

	ch       chan FoldedCard
	done     chan struct{}
	closeMu  sync.Mutex
	closed   bool
	seenOnce map[string]struct{}
	seenMu   sync.Mutex
}

// NewAsyncMicroBatchTranslator spawns the coalescing dispatcher + bounded parallel batch workers.
func NewAsyncMicroBatchTranslator(
	ctx context.Context,
	client *http.Client,
	cfg TranslatorConfig,
	onPatches func(patches []CardTranslationPatch, updatedCards []FoldedCard),
) *AsyncMicroBatchTranslator {
	subCtx, cancel := context.WithCancel(ctx)
	t := &AsyncMicroBatchTranslator{
		ctx:       subCtx,
		cancel:    cancel,
		client:    client,
		cfg:       cfg,
		onPatches: onPatches,
		ch:        make(chan FoldedCard, 512),
		done:      make(chan struct{}),
		seenOnce:  make(map[string]struct{}, 256),
	}
	go t.loop()
	return t
}

// Submit queues foreign cards without blocking the caller.
func (t *AsyncMicroBatchTranslator) Submit(cards []FoldedCard) {
	if t == nil || len(cards) == 0 {
		return
	}
	t.closeMu.Lock()
	if t.closed {
		t.closeMu.Unlock()
		return
	}
	t.closeMu.Unlock()

	for _, c := range cards {
		if c.TitleZh != "" || !NeedsChineseTranslation(c.Title, c.Snippet) {
			continue
		}
		t.seenMu.Lock()
		if _, dup := t.seenOnce[c.ID]; dup {
			t.seenMu.Unlock()
			continue
		}
		t.seenOnce[c.ID] = struct{}{}
		t.seenMu.Unlock()

		select {
		case t.ch <- c:
		case <-t.ctx.Done():
			return
		default:
		}
	}
}

// CloseAndWait flushes all queued cards and waits for parallel batches to finish
// (up to 6s for free tier / 12s for LLM), then cancels any lingering HTTP calls safely.
func (t *AsyncMicroBatchTranslator) CloseAndWait() {
	if t == nil {
		return
	}
	t.closeMu.Lock()
	if !t.closed {
		t.closed = true
		close(t.ch)
	}
	t.closeMu.Unlock()

	waitBudget := 8 * time.Second
	if t.cfg.effectiveMode() == "llm" && t.cfg.hasLLM() {
		waitBudget = 14 * time.Second
	}
	timer := time.NewTimer(waitBudget)
	defer timer.Stop()
	select {
	case <-t.done:
	case <-timer.C:
		t.cancel()
	case <-t.ctx.Done():
	}
}

func (t *AsyncMicroBatchTranslator) loop() {
	defer close(t.done)
	const maxBatch = 20
	const flushWindow = 160 * time.Millisecond

	sem := make(chan struct{}, 4) // Up to 4 concurrent batch translation calls
	var batchWg sync.WaitGroup

	buf := make([]FoldedCard, 0, maxBatch)
	var timer *time.Timer
	var timerC <-chan time.Time

	flush := func() {
		if timer != nil {
			timer.Stop()
			timer = nil
			timerC = nil
		}
		if len(buf) == 0 || t.ctx.Err() != nil {
			buf = buf[:0]
			return
		}
		batch := make([]FoldedCard, len(buf))
		copy(batch, buf)
		buf = buf[:0]

		batchWg.Add(1)
		go func(items []FoldedCard) {
			defer batchWg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-t.ctx.Done():
				return
			}
			translated := TranslateCards(t.ctx, t.client, t.cfg, items)
			if t.ctx.Err() != nil {
				return
			}
			var patches []CardTranslationPatch
			var updated []FoldedCard
			for _, c := range translated {
				if c.TitleZh != "" {
					patches = append(patches, CardTranslationPatch{
						ID:           c.ID,
						TitleZh:      c.TitleZh,
						SnippetZh:    c.SnippetZh,
						TranslatedBy: c.TranslatedBy,
					})
					updated = append(updated, c)
				}
			}
			if len(patches) > 0 && t.onPatches != nil && t.ctx.Err() == nil {
				t.onPatches(patches, updated)
			}
		}(batch)
	}

	for {
		select {
		case <-t.ctx.Done():
			batchWg.Wait()
			return
		case card, ok := <-t.ch:
			if !ok {
				flush()
				batchWg.Wait()
				return
			}
			buf = append(buf, card)
			if len(buf) >= maxBatch {
				flush()
			} else if timer == nil {
				timer = time.NewTimer(flushWindow)
				timerC = timer.C
			}
		case <-timerC:
			flush()
		}
	}
}

type pendingCardTrans struct {
	idx      int
	cacheKey string
	title    string
	snippet  string
}

// TranslateCards batch-translates foreign FoldedCards into natural Chinese, populating
// TitleZh, SnippetZh, and TranslatedBy while preserving original Title/Snippet.
func TranslateCards(ctx context.Context, client *http.Client, cfg TranslatorConfig, cards []FoldedCard) []FoldedCard {
	if len(cards) == 0 {
		return cards
	}
	mode := cfg.effectiveMode()
	if mode == "off" {
		return cards
	}

	out := make([]FoldedCard, len(cards))
	copy(out, cards)

	var pending []pendingCardTrans
	for i := range out {
		if out[i].TitleZh != "" || !NeedsChineseTranslation(out[i].Title, out[i].Snippet) {
			continue
		}
		ck := cardCacheKey(mode, cfg.Model, out[i].Title, out[i].Snippet)
		transCacheMu.RLock()
		cached, ok := cardTransCache[ck]
		transCacheMu.RUnlock()
		if ok {
			out[i].TitleZh = cached.TitleZh
			out[i].SnippetZh = cached.SnippetZh
			out[i].TranslatedBy = cached.TranslatedBy
			continue
		}
		// Only send snippet for translation when snippet itself is non-Chinese;
		// skipping Chinese open-engine metadata ("Rutor 俄区破解 · 496 MB") cuts LLM tokens & latency in half!
		snipToSend := ""
		if out[i].Snippet != "" && NeedsChineseTranslation(out[i].Snippet, "") {
			snipToSend = truncateRunes(out[i].Snippet, 200)
		}
		pending = append(pending, pendingCardTrans{
			idx:      i,
			cacheKey: ck,
			title:    truncateRunes(out[i].Title, 140),
			snippet:  snipToSend,
		})
	}

	if len(pending) == 0 {
		return out
	}

	const batchSize = 20
	for start := 0; start < len(pending); start += batchSize {
		end := start + batchSize
		if end > len(pending) {
			end = len(pending)
		}
		chunk := pending[start:end]

		var translated []llmCardItem
		var usedBy string
		var err error

		if mode == "llm" && cfg.hasLLM() {
			inBatch := make([]llmCardItem, len(chunk))
			for j, p := range chunk {
				inBatch[j] = llmCardItem{I: j, T: p.title, S: p.snippet}
			}
			translated, err = translateCardsLLM(ctx, client, cfg, inBatch)
			if err == nil && len(translated) > 0 {
				usedBy = "ai"
			}
		}

		if usedBy == "" && (mode != "llm" || cfg.Mode == "" || cfg.Mode == "auto") {
			translated = translateCardsFree(ctx, client, chunkTitlesAndSnippets(chunk))
			if len(translated) > 0 {
				usedBy = "free"
			}
		}

		if usedBy == "" {
			continue
		}

		byIdx := make(map[int]llmCardItem, len(translated))
		for _, tr := range translated {
			byIdx[tr.I] = tr
		}

		transCacheMu.Lock()
		if len(cardTransCache) > 4096 {
			cardTransCache = make(map[string]cachedCardTrans)
		}
		for j, p := range chunk {
			tr, ok := byIdx[j]
			if !ok {
				continue
			}
			tZh := strings.TrimSpace(tr.T)
			sZh := strings.TrimSpace(tr.S)
			if tZh == "" {
				continue
			}
			out[p.idx].TitleZh = tZh
			out[p.idx].SnippetZh = sZh
			out[p.idx].TranslatedBy = usedBy
			cardTransCache[p.cacheKey] = cachedCardTrans{
				TitleZh:      tZh,
				SnippetZh:    sZh,
				TranslatedBy: usedBy,
			}
		}
		transCacheMu.Unlock()
	}

	return out
}

type rawTitleSnippet struct {
	title   string
	snippet string
}

func chunkTitlesAndSnippets(chunk []pendingCardTrans) []rawTitleSnippet {
	out := make([]rawTitleSnippet, len(chunk))
	for i, c := range chunk {
		out[i] = rawTitleSnippet{title: c.title, snippet: c.snippet}
	}
	return out
}

func cardCacheKey(mode, model, title, snippet string) string {
	h := sha1.Sum([]byte(mode + "|" + model + "|" + title + "\n" + truncateRunes(snippet, 220)))
	return hex.EncodeToString(h[:10])
}

// ---------- Tier 1: OpenAI-Compatible LLM Domain-Aware Translation ----------

type llmCardItem struct {
	I int    `json:"i"`
	T string `json:"t"`
	S string `json:"s,omitempty"`
}

func resolveChatCompletionsURL(baseURL string) string {
	u := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if strings.HasSuffix(u, "/chat/completions") {
		return u
	}
	if strings.HasSuffix(u, "/v1") {
		return u + "/chat/completions"
	}
	return u + "/v1/chat/completions"
}

func callOpenAIChat(ctx context.Context, client *http.Client, cfg TranslatorConfig, systemPrompt, userPrompt string, timeout time.Duration) (string, error) {
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	bodyObj := map[string]any{
		"model":       strings.TrimSpace(cfg.Model),
		"temperature": 0.15,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
	}
	payload, err := json.Marshal(bodyObj)
	if err != nil {
		return "", err
	}

	endpoint := resolveChatCompletionsURL(cfg.BaseURL)
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(cfg.APIKey))

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("llm status %d: %s", resp.StatusCode, truncateRunes(string(raw), 160))
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("empty llm choices")
	}
	return stripMarkdownJSONFence(parsed.Choices[0].Message.Content), nil
}

func stripMarkdownJSONFence(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		if idx := strings.IndexByte(s, '\n'); idx >= 0 {
			s = s[idx+1:]
		}
		if end := strings.LastIndex(s, "```"); end >= 0 {
			s = s[:end]
		}
	}
	return strings.TrimSpace(s)
}

func translateQueryLLM(ctx context.Context, client *http.Client, cfg TranslatorConfig, kw string, langs []string) (map[string]string, error) {
	langList := strings.Join(langs, ", ")
	sys := "你是精通全球软件破解、PC/Switch游戏、二次元、同人、黄油、里番与成人资源社区的搜索关键词本地化专家。" +
		"请把用户的搜索词转换成外网 Telegram 频道和资源站真正在用的地道搜索词（如：老头环→Elden Ring/エルデンリング，破解软件→cracked software/взлом，黄油→eroge/エロゲ，无修正→uncensored/無修正）。" +
		"只输出一个合法 JSON 对象，key 严格为目标语言代码，value 为简洁精准的搜索词，不要任何额外解释。"
	user := fmt.Sprintf("目标语言: [%s]\n原搜索词: %s", langList, kw)

	content, err := callOpenAIChat(ctx, client, cfg, sys, user, 15*time.Second)
	if err != nil {
		return nil, err
	}
	var res map[string]string
	if err := json.Unmarshal([]byte(content), &res); err != nil {
		if l, r := strings.IndexByte(content, '{'), strings.LastIndexByte(content, '}'); l >= 0 && r > l {
			if err2 := json.Unmarshal([]byte(content[l:r+1]), &res); err2 == nil {
				return res, nil
			}
		}
		return nil, err
	}
	return res, nil
}

func translateCardsLLM(ctx context.Context, client *http.Client, cfg TranslatorConfig, batch []llmCardItem) ([]llmCardItem, error) {
	sys := "你是资深中文资源社区本地化编辑，擅长把外文软件、破解工具、游戏、黄油、影视、二次元与成人资源帖自然流畅地译成地道简体中文，绝不使用僵硬机翻腔。\n" +
		"规则：\n" +
		"1. 严格保留软件名、版本号(v1.2.3)、破解/压制组名(FitGirl/DODI/RUNE/ReVanced)、引擎名(RPGM/Ren'Py/Unity)、格式后缀(NSP/XCI/APK/IPA/FPKG/HEVC/4K)、DLsite编号(RJ/VJ)与番号(FC2-PPV/SSIS等)原样不乱翻；\n" +
		"2. 标题(t)译成简练清晰的中文资源标题，摘要(s)译成自然通顺的中文简介（原 s 为空则输出空字符串）；\n" +
		"3. 严格返回与输入等长的 JSON 数组 `[{\"i\":0,\"t\":\"...\",\"s\":\"...\"}]`，禁止输出多余解释。"
	payload, _ := json.Marshal(batch)
	content, err := callOpenAIChat(ctx, client, cfg, sys, string(payload), 20*time.Second)
	if err != nil {
		return nil, err
	}
	var res []llmCardItem
	if err := json.Unmarshal([]byte(content), &res); err != nil {
		if l, r := strings.IndexByte(content, '['), strings.LastIndexByte(content, ']'); l >= 0 && r > l {
			if err2 := json.Unmarshal([]byte(content[l:r+1]), &res); err2 == nil {
				return res, nil
			}
		}
		return nil, err
	}
	return res, nil
}

// ---------- Tier 2: Zero-Config Free Translation with Glossary Protection ----------

func hasCJK(s string) bool {
	for _, r := range s {
		if r >= 0x4E00 && r <= 0x9FFF {
			return true
		}
	}
	return false
}

func translateQueryFree(ctx context.Context, client *http.Client, kw string, langs []string) map[string]string {
	out := make(map[string]string, len(langs))
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, lang := range langs {
		wg.Add(1)
		go func(target string) {
			defer wg.Done()
			pre := kw
			if gmap, ok := zhGlossaryByLang[target]; ok {
				for zhTerm, foreignTerm := range gmap {
					if strings.Contains(pre, zhTerm) {
						pre = strings.ReplaceAll(pre, zhTerm, " "+foreignTerm+" ")
					}
				}
			}
			pre = strings.Join(strings.Fields(pre), " ")
			if !hasCJK(pre) && target == "en" {
				mu.Lock()
				out[target] = pre
				mu.Unlock()
				return
			}
			tr, err := freeTranslateWithFallback(ctx, client, pre, "zh-CN", target)
			if err == nil && strings.TrimSpace(tr) != "" {
				mu.Lock()
				out[target] = strings.TrimSpace(tr)
				mu.Unlock()
			}
		}(lang)
	}
	wg.Wait()
	return out
}

func protectTerms(text string) (string, map[string]string) {
	tokens := make(map[string]string)
	idx := 0
	protected := reProtectedTerm.ReplaceAllStringFunc(text, func(m string) string {
		key := fmt.Sprintf("ZXQ%dQXZ", idx)
		idx++
		tokens[key] = m
		return key
	})
	return protected, tokens
}

func restoreTerms(text string, tokens map[string]string) string {
	res := text
	for k, v := range tokens {
		res = strings.ReplaceAll(res, k, v)
		res = strings.ReplaceAll(res, strings.ToLower(k), v)
	}
	return res
}

func translateCardsFree(ctx context.Context, client *http.Client, items []rawTitleSnippet) []llmCardItem {
	if len(items) == 0 {
		return nil
	}
	// Group by detected source language ("en" / "ja" / "ru") and skip already-Chinese snippets
	// so Google GTX never misclassifies mixed CJK metadata as "zh-CN" under sl=auto!
	type slot struct {
		itemIdx int
		isSnip  bool
		text    string
		tokens  map[string]string
	}
	buckets := make(map[string][]slot, 3)
	for i, it := range items {
		if NeedsChineseTranslation(it.title, "") {
			lang := DetectTextLang(it.title)
			if lang == "zh" {
				lang = "en"
			}
			pt, tm := protectTerms(it.title)
			buckets[lang] = append(buckets[lang], slot{itemIdx: i, isSnip: false, text: pt, tokens: tm})
		}
		if it.snippet != "" && NeedsChineseTranslation(it.snippet, "") {
			lang := DetectTextLang(it.snippet)
			if lang == "zh" {
				lang = "en"
			}
			ps, sm := protectTerms(it.snippet)
			buckets[lang] = append(buckets[lang], slot{itemIdx: i, isSnip: true, text: ps, tokens: sm})
		}
	}

	results := make([]llmCardItem, len(items))
	for i := range results {
		results[i].I = i
	}

	const sep = "\n§§§\n"
	var mu sync.Mutex
	var wg sync.WaitGroup
	for lang, slots := range buckets {
		if len(slots) == 0 {
			continue
		}
		wg.Add(1)
		go func(srcLang string, group []slot) {
			defer wg.Done()
			lines := make([]string, len(group))
			for idx, s := range group {
				lines[idx] = s.text
			}
			// Prefer native multi-q array batching on clients5 (zero separator corruption, 1:1 alignment!)
			var parts []string
			if !isEndpointCoolingDown("clients5") {
				arr, status, err := clients5TranslateBatch(ctx, client, lines, srcLang, "zh-CN")
				if err == nil && len(arr) == len(lines) {
					parts = arr
				} else if status == http.StatusTooManyRequests {
					markEndpointCooldown("clients5", 60*time.Second)
				}
			}
			if len(parts) == 0 {
				translated, err := freeTranslateWithFallback(ctx, client, strings.Join(lines, sep), srcLang, "zh-CN")
				if err != nil || strings.TrimSpace(translated) == "" {
					return
				}
				parts = strings.Split(translated, "§§§")
			}
			mu.Lock()
			for idx, s := range group {
				if idx >= len(parts) {
					break
				}
				val := strings.TrimSpace(restoreTerms(parts[idx], s.tokens))
				if val == "" {
					continue
				}
				if s.isSnip {
					results[s.itemIdx].S = val
				} else {
					results[s.itemIdx].T = val
				}
			}
			mu.Unlock()
		}(lang, slots)
	}
	wg.Wait()

	out := make([]llmCardItem, 0, len(items))
	for _, r := range results {
		if r.T != "" {
			out = append(out, r)
		}
	}
	return out
}

var (
	freeCooldownMu sync.Mutex
	freeCooldown   = make(map[string]time.Time)
)

func isEndpointCoolingDown(name string) bool {
	freeCooldownMu.Lock()
	defer freeCooldownMu.Unlock()
	if until, ok := freeCooldown[name]; ok && time.Now().Before(until) {
		return true
	}
	return false
}

func markEndpointCooldown(name string, d time.Duration) {
	freeCooldownMu.Lock()
	defer freeCooldownMu.Unlock()
	freeCooldown[name] = time.Now().Add(d)
}

func freeTranslateWithFallback(ctx context.Context, client *http.Client, text, sl, tl string) (string, error) {
	if !isEndpointCoolingDown("clients5") {
		res, status, err := clients5Translate(ctx, client, text, sl, tl)
		if err == nil && strings.TrimSpace(res) != "" {
			return res, nil
		}
		if status == http.StatusTooManyRequests {
			markEndpointCooldown("clients5", 60*time.Second)
		}
	}
	if !isEndpointCoolingDown("gtx") {
		res, status, err := googleGTXTranslate(ctx, client, text, sl, tl)
		if err == nil && strings.TrimSpace(res) != "" {
			return res, nil
		}
		if status == http.StatusTooManyRequests {
			markEndpointCooldown("gtx", 60*time.Second)
		}
	}
	if !isEndpointCoolingDown("mymemory") {
		src := sl
		if src == "auto" {
			src = DetectTextLang(text)
			if src == "zh" {
				src = "zh-CN"
			}
		}
		res, status, err := myMemoryTranslate(ctx, client, text, src, tl)
		if err == nil && strings.TrimSpace(res) != "" {
			return res, nil
		}
		if status == http.StatusTooManyRequests {
			markEndpointCooldown("mymemory", 60*time.Second)
		}
	}
	return "", fmt.Errorf("all free translation endpoints rate-limited")
}

func clients5TranslateBatch(ctx context.Context, client *http.Client, texts []string, sl, tl string) ([]string, int, error) {
	if len(texts) == 0 {
		return nil, http.StatusOK, nil
	}
	reqCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()

	endpoint := fmt.Sprintf("https://clients5.google.com/translate_a/t?client=dict-chrome-ex&sl=%s&tl=%s",
		url.QueryEscape(sl), url.QueryEscape(tl))
	form := url.Values{}
	for _, t := range texts {
		form.Add("q", t)
	}
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", DefaultUserAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, fmt.Errorf("clients5 batch status %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	var strArr []string
	if err := json.Unmarshal(raw, &strArr); err == nil && len(strArr) > 0 {
		return strArr, resp.StatusCode, nil
	}
	var nested [][]any
	if err := json.Unmarshal(raw, &nested); err == nil && len(nested) > 0 {
		out := make([]string, 0, len(nested))
		for _, item := range nested {
			if len(item) > 0 {
				if s, ok := item[0].(string); ok {
					out = append(out, s)
				}
			}
		}
		if len(out) > 0 {
			return out, resp.StatusCode, nil
		}
	}
	return nil, resp.StatusCode, fmt.Errorf("clients5 batch parse error")
}

func clients5Translate(ctx context.Context, client *http.Client, text, sl, tl string) (string, int, error) {
	arr, status, err := clients5TranslateBatch(ctx, client, []string{text}, sl, tl)
	if err != nil || len(arr) == 0 {
		return "", status, err
	}
	return strings.Join(arr, "\n"), status, nil
}

func myMemoryTranslate(ctx context.Context, client *http.Client, text, sl, tl string) (string, int, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	u := fmt.Sprintf("https://api.mymemory.translated.net/get?q=%s&langpair=%s|%s",
		url.QueryEscape(truncateRunes(text, 480)), url.QueryEscape(sl), url.QueryEscape(tl))
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, u, nil)
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("User-Agent", DefaultUserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", resp.StatusCode, fmt.Errorf("mymemory status %d", resp.StatusCode)
	}
	var parsed struct {
		ResponseData struct {
			TranslatedText string `json:"translatedText"`
		} `json:"responseData"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 512<<10)).Decode(&parsed); err != nil {
		return "", resp.StatusCode, err
	}
	return strings.TrimSpace(parsed.ResponseData.TranslatedText), resp.StatusCode, nil
}

func googleGTXTranslate(ctx context.Context, client *http.Client, text, sl, tl string) (string, int, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	endpoint := fmt.Sprintf("https://translate.googleapis.com/translate_a/single?client=gtx&sl=%s&tl=%s&dt=t",
		url.QueryEscape(sl), url.QueryEscape(tl))
	form := url.Values{}
	form.Set("q", text)
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", DefaultUserAgent)

	resp, err := client.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", resp.StatusCode, fmt.Errorf("gtx status %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", resp.StatusCode, err
	}

	var outer []any
	if err := json.Unmarshal(raw, &outer); err != nil || len(outer) == 0 {
		return "", resp.StatusCode, fmt.Errorf("gtx parse error")
	}
	segs, ok := outer[0].([]any)
	if !ok {
		return "", resp.StatusCode, fmt.Errorf("gtx segments missing")
	}
	var sb strings.Builder
	for _, seg := range segs {
		arr, ok := seg.([]any)
		if !ok || len(arr) == 0 {
			continue
		}
		if piece, ok := arr[0].(string); ok {
			sb.WriteString(piece)
		}
	}
	return sb.String(), resp.StatusCode, nil
}
