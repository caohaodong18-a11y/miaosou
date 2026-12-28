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
func DetectTextLang(text string) string {
	var jaKana, cjk, cyr, lat int
	for _, r := range text {
		switch {
		case (r >= 0x3040 && r <= 0x30FF):
			jaKana++
		case (r >= 0x4E00 && r <= 0x9FFF):
			cjk++
		case (r >= 0x0400 && r <= 0x04FF):
			cyr++
		case unicode.IsLetter(r) && r < 0x0250:
			lat++
		}
	}
	if jaKana >= 3 && jaKana*2 >= cjk {
		return "ja"
	}
	if cjk >= 4 && cjk*2 >= lat && cyr < 4 {
		return "zh"
	}
	if cyr >= 4 {
		return "ru"
	}
	if lat >= 4 {
		return "en"
	}
	if cjk > 0 {
		return "zh"
	}
	return "en"
}

// NeedsChineseTranslation returns true when a card's title/snippet is predominantly non-Chinese.
func NeedsChineseTranslation(title, snippet string) bool {
	sample := strings.TrimSpace(title)
	if len([]rune(sample)) < 12 && snippet != "" {
		sample += " " + truncateRunes(snippet, 120)
	}
	if sample == "" {
		return false
	}
	lang := DetectTextLang(sample)
	return lang != "zh"
}

// Curated resource-community glossary for free fallback (prevents awkward literal translations).
var zhGlossaryByLang = map[string]map[string]string{
	"en": {
		"破解版": "cracked", "破解": "crack", "学习版": "repack", "免安装": "portable",
		"去广告": "mod apk", "解锁版": "unlocked mod", "安卓": "android", "软件": "software",
		"单机游戏": "pc game", "主机游戏": "console game", "汉化": "chinese", "补丁": "patch",
		"无修正": "uncensored", "无码": "uncensored", "里番": "hentai", "同人志": "doujinshi",
		"本子": "doujinshi", "黄油": "eroge", "韩漫": "manhwa 18+", "写真": "gravure",
		"福利": "nsfw", "步兵": "uncensored", "中文字幕": "chinese sub", "磁力": "magnet",
	},
	"ja": {
		"破解版": "クラック", "破解": "クラック", "安卓": "Android", "软件": "ソフト",
		"单机游戏": "PCゲーム", "无修正": "無修正", "无码": "無修正", "里番": "エロアニメ",
		"同人志": "同人誌", "本子": "同人誌", "黄油": "エロゲ", "韩漫": "韓国エロ漫画",
		"写真": "グラビア", "步兵": "無修正", "中文字幕": "中国語字幕",
	},
	"ru": {
		"破解版": "взлом", "破解": "кряк", "学习版": "репак", "去广告": "мод apk",
		"安卓": "андроид", "软件": "программы", "单机游戏": "игры пк", "游戏": "игры",
		"无修正": "без цензуры", "里番": "хентай", "同人志": "додзинси", "黄油": "хентай игры",
	},
}

// Terms protected from mangling during free fallback translation.
var reProtectedTerm = regexp.MustCompile(`(?i)\b(FitGirl|DODI|ElAmigos|RUNE|TENOKE|EMPRESS|SKIDROW|CODEX|ReVanced|Magisk|LSPosed|PikPak|GitHub|NSP|XCI|NSZ|FPKG|PKG|APK|IPA|Mod|Repack|Portable|Crack|Patch|Keygen|Uncensored|Hentai|Doujinshi|Galgame|Eroge|F95zone|JAV|FC2-PPV-\d+|[A-Z]{2,6}-\d{3,5}|v\d+(?:\.\d+){1,3}|4K|2160p|1080p|720p|HEVC|x265|x264|HDR|FLAC)\b`)

// TranslateQuery translates a search keyword into each requested target language ("en", "ja", "ru").
// Returns map[lang]translatedQuery (only non-empty entries that differ from original).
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

	// Clean up & drop identical echoes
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
		pending = append(pending, pendingCardTrans{
			idx:      i,
			cacheKey: ck,
			title:    truncateRunes(out[i].Title, 140),
			snippet:  truncateRunes(out[i].Snippet, 220),
		})
	}

	if len(pending) == 0 {
		return out
	}

	// Process in batches of up to 12 cards for low latency and high prompt fidelity
	const batchSize = 12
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
	sys := "你是精通全球软件破解、PC/Switch游戏、二次元、同人、里番与成人资源社区的搜索关键词本地化专家。" +
		"请把用户的搜索词转换成外网 Telegram 频道和资源站真正在用的地道搜索词（如：老头环→Elden Ring/エルデンリング，破解软件→cracked software/взлом，无修正→uncensored/無修正）。" +
		"只输出一个合法 JSON 对象，key 严格为目标语言代码，value 为简洁精准的搜索词，不要任何额外解释。"
	user := fmt.Sprintf("目标语言: [%s]\n原搜索词: %s", langList, kw)

	content, err := callOpenAIChat(ctx, client, cfg, sys, user, 15*time.Second)
	if err != nil {
		return nil, err
	}
	var res map[string]string
	if err := json.Unmarshal([]byte(content), &res); err != nil {
		// Try locating first '{' ... last '}'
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
	sys := "你是资深中文资源社区本地化编辑，擅长把外文软件、游戏、影视、二次元与成人资源帖自然流畅地译成地道简体中文，绝不使用僵硬机翻腔。\n" +
		"规则：\n" +
		"1. 严格保留软件名、版本号(v1.2.3)、破解/压制组名(FitGirl/DODI/RUNE/ReVanced)、格式后缀(NSP/XCI/APK/IPA/FPKG/HEVC/4K)、番号(FC2-PPV/SSIS等)原样不乱翻；\n" +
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
			// Apply community glossary substitutions first for idiomatic terms
			pre := kw
			if gmap, ok := zhGlossaryByLang[target]; ok {
				for zhTerm, foreignTerm := range gmap {
					if strings.Contains(pre, zhTerm) {
						pre = strings.ReplaceAll(pre, zhTerm, " "+foreignTerm+" ")
					}
				}
			}
			pre = strings.Join(strings.Fields(pre), " ")
			// Only skip remote translation if ALL CJK characters were already converted by glossary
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
	const sep = "\n§§§\n"
	var lines []string
	tokenMaps := make([]map[string]string, 0, len(items)*2)

	for _, it := range items {
		pt, tm := protectTerms(it.title)
		lines = append(lines, pt)
		tokenMaps = append(tokenMaps, tm)

		if it.snippet != "" {
			ps, sm := protectTerms(it.snippet)
			lines = append(lines, ps)
			tokenMaps = append(tokenMaps, sm)
		} else {
			lines = append(lines, "")
			tokenMaps = append(tokenMaps, nil)
		}
	}

	joined := strings.Join(lines, sep)
	translated, err := freeTranslateWithFallback(ctx, client, joined, "auto", "zh-CN")
	if err != nil || strings.TrimSpace(translated) == "" {
		return nil
	}

	parts := strings.Split(translated, "§§§")
	out := make([]llmCardItem, 0, len(items))
	for i := range items {
		tIdx := i * 2
		sIdx := i*2 + 1
		if tIdx >= len(parts) {
			break
		}
		tZh := strings.TrimSpace(restoreTerms(parts[tIdx], tokenMaps[tIdx]))
		sZh := ""
		if sIdx < len(parts) && items[i].snippet != "" {
			sZh = strings.TrimSpace(restoreTerms(parts[sIdx], tokenMaps[sIdx]))
		}
		if tZh != "" {
			out = append(out, llmCardItem{I: i, T: tZh, S: sZh})
		}
	}
	return out
}

func freeTranslateWithFallback(ctx context.Context, client *http.Client, text, sl, tl string) (string, error) {
	if res, err := googleGTXTranslate(ctx, client, text, sl, tl); err == nil && strings.TrimSpace(res) != "" {
		return res, nil
	}
	src := sl
	if src == "auto" {
		src = DetectTextLang(text)
		if src == "zh" {
			src = "zh-CN"
		}
	}
	return myMemoryTranslate(ctx, client, text, src, tl)
}

func myMemoryTranslate(ctx context.Context, client *http.Client, text, sl, tl string) (string, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	u := fmt.Sprintf("https://api.mymemory.translated.net/get?q=%s&langpair=%s|%s",
		url.QueryEscape(truncateRunes(text, 480)), url.QueryEscape(sl), url.QueryEscape(tl))
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", DefaultUserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("mymemory status %d", resp.StatusCode)
	}
	var parsed struct {
		ResponseData struct {
			TranslatedText string `json:"translatedText"`
		} `json:"responseData"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 512<<10)).Decode(&parsed); err != nil {
		return "", err
	}
	return strings.TrimSpace(parsed.ResponseData.TranslatedText), nil
}

func googleGTXTranslate(ctx context.Context, client *http.Client, text, sl, tl string) (string, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()

	u := fmt.Sprintf("https://translate.googleapis.com/translate_a/single?client=gtx&sl=%s&tl=%s&dt=t&q=%s",
		url.QueryEscape(sl), url.QueryEscape(tl), url.QueryEscape(text))
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", DefaultUserAgent)

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("gtx status %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}

	// Response format: [[[ "translated segment", "source segment", ...], ...], ...]
	var outer []any
	if err := json.Unmarshal(raw, &outer); err != nil || len(outer) == 0 {
		return "", fmt.Errorf("gtx parse error")
	}
	segs, ok := outer[0].([]any)
	if !ok {
		return "", fmt.Errorf("gtx segments missing")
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
	return sb.String(), nil
}
