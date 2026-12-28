package miaosou

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"pansou/service"
)

const EngineVersion = "1.5.1-miaosou"

// T1 fast high-yield PanSou plugins used on Page 1; remaining plugins wake up on Page 2+ deep digging.
var fastPluginSet = map[string]struct{}{
	"quarksoo": {}, "quark4k": {}, "quarkres": {}, "quarktv": {},
	"pansearch": {}, "hunhepan": {}, "aipan": {}, "clmao": {},
	"cldi": {}, "nyaa": {}, "thepiratebay": {}, "u3c3": {},
	"gying": {}, "hdmoli": {}, "libvio": {}, "dy4k": {},
	"dygang": {}, "feikuai": {}, "pan365": {}, "panlian": {},
	"yingso": {}, "yunso": {}, "yunsou": {}, "sousou": {},
	"miosou": {}, "nsgame": {}, "xb6v": {}, "zxzj": {},
}

// RegisterRoutes mounts MiaoSou v2 streaming, deep pagination, discovery, presets, health, and runtime-config APIs.
func RegisterRoutes(apiGroup *gin.RouterGroup, searchSvc *service.SearchService) {
	v2 := apiGroup.Group("/v2")
	{
		v2.GET("/health", func(c *gin.Context) {
			pluginCount := 0
			if searchSvc != nil && searchSvc.GetPluginManager() != nil {
				pluginCount = len(searchSvc.GetPluginManager().GetPlugins())
			}
			c.JSON(http.StatusOK, gin.H{
				"status":         "ok",
				"engine":         "miaosou",
				"version":        EngineVersion,
				"plugin_count":   pluginCount,
				"preset_count":   len(DefaultPresetChannels()),
				"runtime_config": GetRuntimeConfig(),
				"tg":             service.TGReachabilitySnapshot(),
			})
		})

		v2.GET("/health/sources", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"sources": SnapshotChannelHealth(),
			})
		})

		v2.POST("/health/reset", func(c *gin.Context) {
			ResetChannelHealth()
			c.JSON(http.StatusOK, gin.H{"status": "reset"})
		})

		v2.GET("/presets", func(c *gin.Context) {
			pluginNames := []string{}
			if searchSvc != nil && searchSvc.GetPluginManager() != nil {
				for _, p := range searchSvc.GetPluginManager().GetPlugins() {
					pluginNames = append(pluginNames, p.Name())
				}
			}
			c.JSON(http.StatusOK, gin.H{
				"channels":            DefaultPresetChannels(),
				"default_ad_keywords": DefaultAdKeywords,
				"plugins":             pluginNames,
			})
		})

		v2.GET("/runtime-config", func(c *gin.Context) {
			c.JSON(http.StatusOK, GetRuntimeConfig())
		})

		v2.POST("/runtime-config", func(c *gin.Context) {
			var req RuntimeConfig
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			updated := SetRuntimeConfig(req)
			c.JSON(http.StatusOK, updated)
		})

		v2.POST("/shutdown", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "shutting_down", "version": EngineVersion})
			go func() {
				time.Sleep(120 * time.Millisecond)
				os.Exit(0)
			}()
		})

		v2.POST("/rpc-push", func(c *gin.Context) {
			var req RPCPushRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			msg, err := PushToDownloader(c.Request.Context(), req)
			if err != nil {
				c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"status": "ok", "message": msg})
		})

		v2.POST("/translate-test", func(c *gin.Context) {
			var body struct {
				Keyword    string           `json:"kw"`
				Languages  []string         `json:"languages"`
				Translator TranslatorConfig `json:"translator"`
				ProxyURL   string           `json:"proxy_url"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			kw := strings.TrimSpace(body.Keyword)
			if kw == "" {
				kw = "老头环 破解版"
			}
			langs := NormalizeSearchLangs(body.Languages)
			if len(langs) == 0 {
				langs = []string{"en", "ja", "ru"}
			}
			client := BuildHTTPClient(body.ProxyURL, 22*time.Second)

			llmErr := ""
			qMap := make(map[string]string)
			effMode := body.Translator.effectiveMode()
			if effMode == "llm" && body.Translator.hasLLM() {
				res, err := translateQueryLLM(c.Request.Context(), client, body.Translator, kw, langs)
				if err != nil {
					llmErr = err.Error()
					if body.Translator.Mode == "" || body.Translator.Mode == "auto" {
						qMap = translateQueryFree(c.Request.Context(), client, kw, langs)
					}
				} else if res != nil {
					qMap = res
				}
			} else if effMode != "off" {
				if res := TranslateQuery(c.Request.Context(), client, body.Translator, kw, langs); res != nil {
					qMap = res
				}
			}
			if qMap == nil {
				qMap = make(map[string]string)
			}

			sample := []FoldedCard{{
				ID:         "test-1",
				Title:      "Elden Ring Shadow of the Erdtree v1.16 [FitGirl Repack]",
				Snippet:    "Includes all DLCs, lossless repack with English/Chinese subtitles.",
				Channels:   []string{},
				Sources:    []string{},
				Links:      []ResourceLink{},
				CloudTypes: []string{},
			}}
			trCards := TranslateCards(c.Request.Context(), client, body.Translator, sample)
			c.JSON(http.StatusOK, gin.H{
				"effective_mode":     effMode,
				"llm_error":          llmErr,
				"translated_queries": qMap,
				"sample_card":        trCards[0],
			})
		})

		v2.POST("/stream", func(c *gin.Context) {
			var req StreamRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body: " + err.Error()})
				return
			}
			handleStreamSearch(c, searchSvc, req)
		})

		v2.GET("/stream", func(c *gin.Context) {
			req := StreamRequest{
				Keyword:   c.Query("kw"),
				Mode:      SearchMode(c.DefaultQuery("mode", string(ModePan))),
				AdultMode: AdultMode(c.DefaultQuery("adult_mode", string(AdultOff))),
				TGMirror:  c.Query("tg_mirror"),
				ProxyURL:  c.Query("proxy_url"),
				SortBy:    c.DefaultQuery("sort_by", "relevance"),
			}
			if chs := c.Query("channels"); chs != "" {
				req.Channels = splitCSV(chs)
			}
			if achs := c.Query("adult_channels"); achs != "" {
				req.AdultChannels = splitCSV(achs)
			}
			handleStreamSearch(c, searchSvc, req)
		})
	}
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func writeSSE(w http.ResponseWriter, flusher http.Flusher, mu *sync.Mutex, event string, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data)
	if flusher != nil {
		flusher.Flush()
	}
}

type chanTask struct {
	name        string
	isAdult     bool
	beforeMsgID string
}

// selectTieredChannels picks healthy T1 channels on Page 1 with language-bucket quotas
// (so enabled EN/JA/RU channels are guaranteed Page 1 slots instead of being crowded out by ZH),
// and on Page 2+ paginates prior-page channels via &before= cursors while waking up T2 channels.
func selectTieredChannels(pool []string, isAdult bool, page int, cursors map[string]string, searchLangs []string, chanLangMap map[string]string) ([]chanTask, bool) {
	const t1BatchSize = 26
	const t2BatchSize = 26

	// Order healthy channels first, demoted dead channels last
	var healthy, demoted []string
	for _, ch := range pool {
		n := normalizeChannelName(ch)
		if n == "" {
			continue
		}
		if IsChannelDemoted(n) {
			demoted = append(demoted, ch)
		} else {
			healthy = append(healthy, ch)
		}
	}
	ordered := append(healthy, demoted...)

	if page <= 1 {
		if len(searchLangs) > 0 && len(chanLangMap) > 0 {
			wanted := make(map[string]bool, len(searchLangs))
			for _, l := range searchLangs {
				wanted[l] = true
			}
			byLang := make(map[string][]string)
			var zhPool []string
			for _, ch := range ordered {
				l := chanLangMap[normalizeChannelName(ch)]
				if l == "" {
					l = "zh"
				}
				if wanted[l] {
					byLang[l] = append(byLang[l], ch)
				} else if l == "zh" {
					zhPool = append(zhPool, ch)
				}
			}
			var tasks []chanTask
			used := make(map[string]struct{})
			// Allocate guaranteed slots per selected foreign language first
			for _, l := range searchLangs {
				list := byLang[l]
				quota := 8
				if quota > len(list) {
					quota = len(list)
				}
				for _, ch := range list[:quota] {
					tasks = append(tasks, chanTask{name: ch, isAdult: isAdult})
					used[normalizeChannelName(ch)] = struct{}{}
				}
			}
			// Fill remaining slots with Chinese channels (at least 12)
			zhQuota := t1BatchSize - len(tasks)
			if zhQuota < 12 {
				zhQuota = 12
			}
			for _, ch := range zhPool {
				if zhQuota <= 0 {
					break
				}
				if _, ok := used[normalizeChannelName(ch)]; ok {
					continue
				}
				tasks = append(tasks, chanTask{name: ch, isAdult: isAdult})
				used[normalizeChannelName(ch)] = struct{}{}
				zhQuota--
			}
			return tasks, len(ordered) > len(tasks) || len(tasks) > 0
		}

		limit := t1BatchSize
		if limit > len(ordered) {
			limit = len(ordered)
		}
		tasks := make([]chanTask, 0, limit)
		for _, ch := range ordered[:limit] {
			tasks = append(tasks, chanTask{name: ch, isAdult: isAdult})
		}
		hasMore := len(ordered) > limit || len(tasks) > 0
		return tasks, hasMore
	}

	// Page >= 2:
	// 1. Advance history cursor (&before=) on up to 16 active channels that returned a cursor
	var tasks []chanTask
	scheduled := make(map[string]struct{})
	cursorUsed := 0
	for _, ch := range ordered {
		if cursorUsed >= 16 {
			break
		}
		norm := normalizeChannelName(ch)
		if cur, ok := cursors[norm]; ok && cur != "" {
			tasks = append(tasks, chanTask{name: ch, isAdult: isAdult, beforeMsgID: cur})
			scheduled[norm] = struct{}{}
			cursorUsed++
		}
	}

	// 2. Wake up the next untouched T2 slice of channels
	t2Start := t1BatchSize + (page-2)*t2BatchSize
	if t2Start < len(ordered) {
		t2End := t2Start + t2BatchSize
		if t2End > len(ordered) {
			t2End = len(ordered)
		}
		for _, ch := range ordered[t2Start:t2End] {
			norm := normalizeChannelName(ch)
			if _, ok := scheduled[norm]; !ok {
				tasks = append(tasks, chanTask{name: ch, isAdult: isAdult})
				scheduled[norm] = struct{}{}
			}
		}
	}

	hasMoreT2 := (t1BatchSize + (page-1)*t2BatchSize) < len(ordered)
	return tasks, hasMoreT2 || cursorUsed > 0
}

func handleStreamSearch(c *gin.Context, searchSvc *service.SearchService, req StreamRequest) {
	kw := strings.TrimSpace(req.Keyword)
	if kw == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kw is required"})
		return
	}
	if req.Mode == "" {
		req.Mode = ModeTelegram
	}
	normMode := NormalizeSearchMode(req.Mode)
	category := strings.ToLower(strings.TrimSpace(req.Category))
	if category == "" {
		category = "all"
	}
	if req.AdultMode == "" {
		req.AdultMode = AdultOff
	}
	if strings.HasPrefix(category, "adult_") && req.AdultMode == AdultOff {
		req.AdultMode = AdultOnly
	}
	page := req.Page
	if page <= 0 {
		page = 1
	}
	strictMatch := true
	if req.StrictMatch != nil {
		strictMatch = *req.StrictMatch
	}
	searchLangs := NormalizeSearchLangs(req.Languages)
	translateResults := len(searchLangs) > 0
	if req.TranslateResults != nil {
		translateResults = *req.TranslateResults
	}
	var transCfg TranslatorConfig
	if req.Translator != nil {
		transCfg = *req.Translator
	}

	w := c.Writer
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	flusher, _ := w.(http.Flusher)
	if flusher != nil {
		flusher.Flush()
	}

	start := time.Now()
	ctx, cancel := context.WithTimeout(c.Request.Context(), 28*time.Second)
	defer cancel()

	client := BuildHTTPClient(req.ProxyURL, 10*time.Second)
	tgBase := ResolveTGBaseURL(req.TGMirror)

	var writeMu sync.Mutex
	var translatedQueries map[string]string
	var altKeywords []string
	if len(searchLangs) > 0 {
		writeSSE(w, flusher, &writeMu, "progress", ProgressEvent{
			Done:      0,
			Total:     1,
			Stage:     "多语种搜词翻译中…",
			ElapsedMs: time.Since(start).Milliseconds(),
		})
		translatedQueries = TranslateQuery(ctx, client, transCfg, kw, searchLangs)
		for _, lang := range searchLangs {
			if q := strings.TrimSpace(translatedQueries[lang]); q != "" {
				altKeywords = append(altKeywords, q)
			}
		}
	}

	filter := NewFilterConfig(req.AdultMode, req.BlockedChannels, req.BlockedKeywords)
	agg := NewFoldingAggregatorWithOptions(filter, AggregatorOptions{
		Keyword:     kw,
		AltKeywords: altKeywords,
		Category:    category,
		StrictMatch: strictMatch,
		SortBy:      req.SortBy,
		SeenIDs:     req.SeenIDs,
		SeenURLs:    req.SeenURLs,
	})
	chanLangMap := ChannelLangMap()
	chanCatMap := ChannelCategoryMap()
	var cursorMu sync.Mutex
	nextCursors := make(map[string]string, len(req.Cursors)+16)
	for k, v := range req.Cursors {
		nextCursors[normalizeChannelName(k)] = v
	}

	var doneTasks atomic.Int32
	var sourcesHit atomic.Int32
	var anyNewCursor atomic.Bool

	filterChannelsByCategory := func(pool []string, cat string) []string {
		if cat == "" || cat == "all" || strings.HasPrefix(cat, "adult_") {
			return pool
		}
		target := cat
		if target == "video" {
			target = "media"
		}
		var matched []string
		for _, ch := range pool {
			c := chanCatMap[normalizeChannelName(ch)]
			if c == target || (target == "media" && c == "general") {
				matched = append(matched, ch)
			}
		}
		if len(matched) == 0 {
			return pool
		}
		return matched
	}

	var tasks []chanTask
	hasMoreChannels := false

	if normMode == ModeTelegram {
		if req.AdultMode == AdultOff || req.AdultMode == AdultMixed {
			chs := req.Channels
			if len(chs) == 0 {
				chs = DefaultConventionalChannelNames()
			}
			chs = filterChannelsByCategory(chs, category)
			picked, more := selectTieredChannels(chs, false, page, nextCursors, searchLangs, chanLangMap)
			tasks = append(tasks, picked...)
			if more {
				hasMoreChannels = true
			}
		}
		if req.AdultMode == AdultMixed || req.AdultMode == AdultOnly {
			achs := req.AdultChannels
			if len(achs) == 0 {
				achs = DefaultAdultChannelNames()
			}
			picked, more := selectTieredChannels(achs, true, page, nextCursors, searchLangs, chanLangMap)
			tasks = append(tasks, picked...)
			if more {
				hasMoreChannels = true
			}
		}
	}

	// Tiered PanSou plugin scheduling (Telegram/Cloud channel only):
	// PanSou plugins are predominantly movie/TV pan aggregators — only enable them for "all" or "video"
	// (or "nsgame" only for "games") so they never pollute Software / Books / Audio categories!
	var pluginsToRun []string
	hasMorePlugins := false
	usePlugins := normMode == ModeTelegram && req.AdultMode != AdultOnly && searchSvc != nil && searchSvc.GetPluginManager() != nil
	if req.PluginsEnabled != nil && !*req.PluginsEnabled {
		usePlugins = false
	}
	if category != "all" && category != "video" && category != "games" {
		usePlugins = false
	}
	if usePlugins {
		var t1Plugs, t2Plugs []string
		for _, p := range searchSvc.GetPluginManager().GetPlugins() {
			name := p.Name()
			if category == "games" {
				if name == "nsgame" {
					t1Plugs = append(t1Plugs, name)
				}
				continue
			}
			if _, fast := fastPluginSet[name]; fast {
				t1Plugs = append(t1Plugs, name)
			} else {
				t2Plugs = append(t2Plugs, name)
			}
		}
		if page == 1 {
			pluginsToRun = t1Plugs
			if len(pluginsToRun) == 0 {
				pluginsToRun = t2Plugs
			}
			hasMorePlugins = len(t2Plugs) > 0
		} else if page == 2 && len(t2Plugs) > 0 {
			pluginsToRun = t2Plugs
		} else {
			usePlugins = false
		}
	}

	totalTasks := len(tasks)
	if usePlugins && len(pluginsToRun) > 0 {
		totalTasks++
	}
	if normMode == ModeTorrents {
		totalTasks += 6 + len(translatedQueries)*3
	}
	if totalTasks == 0 {
		totalTasks = 1
	}

	emitProgress := func(stage string) {
		writeSSE(w, flusher, &writeMu, "progress", ProgressEvent{
			Done:      int(doneTasks.Load()),
			Total:     totalTasks,
			Stage:     stage,
			ElapsedMs: time.Since(start).Milliseconds(),
		})
	}

	emitBatch := func(stage string, items []RawItem) {
		if len(items) == 0 {
			return
		}
		cards := agg.Ingest(items)
		if len(cards) > 0 {
			if translateResults {
				cards = TranslateCards(ctx, client, transCfg, cards)
			}
			sourcesHit.Add(1)
			writeSSE(w, flusher, &writeMu, "batch", BatchEvent{
				Stage: stage,
				Cards: cards,
			})
		}
	}

	emitProgress(fmt.Sprintf("第 %d 轮检索启动", page))

	var wg sync.WaitGroup

	// 1. Concurrent TG channel scraping with bounded concurrency + history cursor tracking
	if len(tasks) > 0 {
		sem := make(chan struct{}, 12)
		for _, t := range tasks {
			wg.Add(1)
			go func(task chanTask) {
				defer wg.Done()
				defer func() {
					doneTasks.Add(1)
					emitProgress("tg:" + task.name)
				}()
				select {
				case sem <- struct{}{}:
					defer func() { <-sem }()
				case <-ctx.Done():
					return
				}
				norm := normalizeChannelName(task.name)
				searchKW := kw
				if chLang := chanLangMap[norm]; chLang != "" && chLang != "zh" {
					if q, ok := translatedQueries[chLang]; ok && q != "" {
						searchKW = q
					}
				}
				scrapeMode := ModePosts
				if req.Mode == ModePan {
					scrapeMode = ModePan
				}
				items, oldestID, err := ScrapeTGChannel(ctx, client, tgBase, task.name, searchKW, task.beforeMsgID, task.isAdult, scrapeMode, req.MaxPerChannel)
				if err == nil {
					cursorMu.Lock()
					if oldestID != "" && oldestID != task.beforeMsgID {
						nextCursors[norm] = oldestID
						anyNewCursor.Store(true)
					} else if task.beforeMsgID != "" {
						// Reached beginning of history for this channel
						delete(nextCursors, norm)
					}
					cursorMu.Unlock()
					if len(items) > 0 {
						emitBatch("tg:"+task.name, items)
					}
				}
			}(t)
		}
	}

	// 2. Tiered PanSou plugin aggregator
	if usePlugins && len(pluginsToRun) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				doneTasks.Add(1)
				emitProgress(fmt.Sprintf("plugins:T%d(%d)", page, len(pluginsToRun)))
			}()
			resp, err := searchSvc.Search(kw, nil, 0, page > 1, "all", "plugin", pluginsToRun, nil, nil)
			if err != nil {
				return
			}
			var raw []RawItem
			for _, r := range resp.Results {
				links := make([]ResourceLink, 0, len(r.Links))
				for _, l := range r.Links {
					links = append(links, ResourceLink{
						Type:     l.Type,
						URL:      l.URL,
						Password: l.Password,
						Source:   "plugin:" + r.Channel,
						Channel:  r.Channel,
						Datetime: l.Datetime,
					})
				}
				raw = append(raw, RawItem{
					Title:    r.Title,
					Snippet:  r.Content,
					Kind:     "pan",
					IsAdult:  false,
					Channel:  r.Channel,
					Source:   "plugin:" + r.Channel,
					Links:    links,
					Images:   r.Images,
					Tags:     r.Tags,
					Datetime: r.Datetime,
				})
			}
			emitBatch("plugins", raw)
		}()
	}

	// 3. Open Multi-Language Torrents & Vertical Engines (strictly separated into ModeTorrents)
	hasMoreDiscover := false
	if normMode == ModeTorrents {
		type openQuery struct {
			lang  string
			query string
		}
		queries := []openQuery{{lang: "orig", query: kw}}
		for _, lang := range searchLangs {
			if q := strings.TrimSpace(translatedQueries[lang]); q != "" {
				queries = append(queries, openQuery{lang: lang, query: q})
			}
		}
		enQuery := kw
		if q := strings.TrimSpace(translatedQueries["en"]); q != "" {
			enQuery = q
		}
		ruQuery := strings.TrimSpace(translatedQueries["ru"])
		if ruQuery == "" && DetectTextLang(kw) == "ru" {
			ruQuery = kw
		}

		launchOpen := func(stage string, fn func() ([]RawItem, error)) {
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer func() {
					doneTasks.Add(1)
					emitProgress(stage)
				}()
				items, err := fn()
				if err == nil && len(items) > 0 {
					emitBatch(stage, items)
				}
			}()
		}

		knabenRan := make(map[string]struct{})
		for _, lq := range queries {
			q := strings.TrimSpace(lq.query)
			if q == "" {
				continue
			}
			if _, dup := knabenRan[strings.ToLower(q)]; dup {
				continue
			}
			knabenRan[strings.ToLower(q)] = struct{}{}
			qCopy, lCopy := q, lq.lang
			launchOpen("open:knaben:"+lCopy, func() ([]RawItem, error) {
				return SearchKnaben(ctx, client, qCopy, page, req.AdultMode, category)
			})
			if req.AdultMode != AdultOnly && !strings.HasPrefix(category, "adult_") {
				launchOpen("open:nyaa:"+lCopy, func() ([]RawItem, error) {
					return SearchNyaaRSS(ctx, client, qCopy, page, false, category)
				})
			}
			if req.AdultMode == AdultMixed || req.AdultMode == AdultOnly || strings.HasPrefix(category, "adult_") {
				launchOpen("open:sukebei:"+lCopy, func() ([]RawItem, error) {
					return SearchNyaaRSS(ctx, client, qCopy, page, true, category)
				})
			}
		}

		if req.AdultMode != AdultOnly && !strings.HasPrefix(category, "adult_") {
			if category == "all" || category == "games" {
				launchOpen("open:fitgirl", func() ([]RawItem, error) {
					return SearchFitGirl(ctx, client, enQuery, page)
				})
				launchOpen("open:dodi", func() ([]RawItem, error) {
					return SearchWPGames(ctx, client, "DODI", "dodi-repacks.site", enQuery, page)
				})
				launchOpen("open:steamrip", func() ([]RawItem, error) {
					return SearchWPGames(ctx, client, "SteamRIP", "steamrip.com", enQuery, page)
				})
			}
			if category == "all" || category == "software" {
				launchOpen("open:github", func() ([]RawItem, error) {
					return SearchGitHubRepos(ctx, client, enQuery, page)
				})
				if page == 1 {
					launchOpen("open:fdroid", func() ([]RawItem, error) {
						return SearchFDroid(ctx, client, enQuery)
					})
				}
			}
			if ruQuery != "" && (category == "all" || category == "games" || category == "software") {
				launchOpen("open:rutor:ru", func() ([]RawItem, error) {
					return SearchRutor(ctx, client, ruQuery, page)
				})
			}
		}
		if page < 8 {
			hasMoreDiscover = true
		}
	}

	wg.Wait()

	totalRaw, totalFolded, skippedSeen := agg.Stats()
	hasMore := hasMoreChannels || hasMorePlugins || hasMoreDiscover || anyNewCursor.Load()
	writeSSE(w, flusher, &writeMu, "done", DoneEvent{
		Page:              page,
		TotalRaw:          totalRaw,
		TotalFolded:       totalFolded,
		SkippedSeen:       skippedSeen,
		ElapsedMs:         time.Since(start).Milliseconds(),
		SourcesHit:        int(sourcesHit.Load()),
		HasMore:           hasMore,
		NextCursors:       nextCursors,
		TranslatedQueries: translatedQueries,
	})
}
