package miaosou

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"pansou/service"
)

const EngineVersion = "2.0.1-miaosou"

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

// Curated PanSou plugin category map so software/books/games queries only hit relevant cloud-drive plugins.
var pluginCategoryAllow = map[string]map[string]struct{}{
	CatGames: {
		"nsgame": {}, "pansearch": {}, "hunhepan": {}, "aipan": {},
	},
	CatSoftware: {
		"pansearch": {}, "hunhepan": {}, "aipan": {}, "quarksoo": {},
	},
	CatBooks: {
		"pansearch": {}, "hunhepan": {}, "quarksoo": {}, "yunsou": {},
	},
}

// RegisterRoutes mounts MiaoSou v2 streaming, deep pagination, discovery, presets, health, cache, and runtime-config APIs.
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
			defaultSourceCache.Clear()
			c.JSON(http.StatusOK, gin.H{"status": "reset"})
		})

		v2.POST("/cache/clear", func(c *gin.Context) {
			defaultSourceCache.Clear()
			c.JSON(http.StatusOK, gin.H{"status": "cleared"})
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
				Mode:      SearchMode(c.DefaultQuery("mode", string(ModeTelegram))),
				Category:  c.DefaultQuery("category", CatAll),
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

type chanTask struct {
	name        string
	isAdult     bool
	beforeMsgID string
}

type openJob struct {
	name     string
	cacheKey string
	fn       func() ([]RawItem, error)
}

// selectTieredChannels picks healthy T1 channels on Page 1 with language-bucket quotas,
// and on Page 2+ paginates prior-page channels via &before= cursors while waking up T2 channels.
func selectTieredChannels(pool []string, isAdult bool, page int, cursors map[string]string, searchLangs []string, chanLangMap map[string]string, batchCap int) ([]chanTask, bool) {
	if batchCap <= 0 {
		batchCap = 26
	}
	t1BatchSize := batchCap
	t2BatchSize := batchCap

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
			zhQuota := t1BatchSize - len(tasks)
			if zhQuota < 10 {
				zhQuota = 10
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
			// Fill remaining slots with any unused channels when pool is smaller than quota
			for _, ch := range ordered {
				if len(tasks) >= t1BatchSize {
					break
				}
				if _, ok := used[normalizeChannelName(ch)]; ok {
					continue
				}
				tasks = append(tasks, chanTask{name: ch, isAdult: isAdult})
				used[normalizeChannelName(ch)] = struct{}{}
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

	// Page >= 2: advance history cursors + wake up next T2 slice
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
	pq := ParseSearchQuery(req.Keyword)
	kw := strings.TrimSpace(pq.CleanQuery)
	if kw == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kw is required"})
		return
	}
	if req.Mode == "" {
		req.Mode = ModeTelegram
	}
	normMode := NormalizeSearchMode(req.Mode)
	category := NormalizeCategory(req.Category)
	if req.AdultMode == "" {
		req.AdultMode = AdultOff
	}
	if IsAdultCategory(category) && req.AdultMode == AdultOff {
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
	translateResults := len(searchLangs) > 0 || normMode == ModeTorrents || normMode == ModeAll
	if req.TranslateResults != nil {
		translateResults = *req.TranslateResults
	}
	var transCfg TranslatorConfig
	if req.Translator != nil {
		transCfg = *req.Translator
	}
	if transCfg.effectiveMode() == "off" {
		translateResults = false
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
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()

	client := BuildHTTPClient(req.ProxyURL, 10*time.Second)
	tgBase := ResolveTGBaseURL(req.TGMirror)

	var writeMu sync.Mutex
	streamClosed := false
	safeWriteSSE := func(event string, payload any) {
		data, err := json.Marshal(payload)
		if err != nil {
			return
		}
		writeMu.Lock()
		defer writeMu.Unlock()
		if streamClosed {
			return
		}
		_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data)
		if flusher != nil {
			flusher.Flush()
		}
	}
	closeStream := func() {
		writeMu.Lock()
		streamClosed = true
		writeMu.Unlock()
	}
	defer closeStream()

	var translatedQueries map[string]string
	var altKeywords []string
	if len(searchLangs) > 0 {
		safeWriteSSE("progress", ProgressEvent{
			Done:      0,
			Total:     1,
			Stage:     "多语种搜词扩展中…",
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
		Keyword:      kw,
		AltKeywords:  altKeywords,
		ExcludeTerms: pq.ExcludeTerms,
		SiteFilters:  pq.SiteFilters,
		Category:     category,
		StrictMatch:  strictMatch,
		SortBy:       req.SortBy,
		SeenIDs:      req.SeenIDs,
		SeenURLs:     req.SeenURLs,
	})

	chanLangMap := ChannelLangMap()
	chanPresetMap := ChannelPresetMap()

	var cursorMu sync.Mutex
	nextCursors := make(map[string]string, len(req.Cursors)+16)
	for k, v := range req.Cursors {
		nextCursors[normalizeChannelName(k)] = v
	}

	var statsMu sync.Mutex
	sourceStats := make([]SourceStat, 0, 32)
	recordStat := func(st SourceStat) {
		statsMu.Lock()
		sourceStats = append(sourceStats, st)
		statsMu.Unlock()
	}

	// Non-blocking micro-batch translator: cards stream immediately at 0ms, Chinese patches follow asynchronously.
	var asyncTranslator *AsyncMicroBatchTranslator
	if translateResults {
		asyncTranslator = NewAsyncMicroBatchTranslator(ctx, client, transCfg, func(patches []CardTranslationPatch, _ []FoldedCard) {
			updatedCards := agg.ApplyTranslationPatches(patches)
			if req.SupportsPatch {
				safeWriteSSE("translate_patch", TranslatePatchEvent{Patches: patches})
			} else if len(updatedCards) > 0 {
				// Backwards-compatible seamless in-place update for v1.5 Android clients!
				safeWriteSSE("batch", BatchEvent{
					Stage: "translate:patch",
					Cards: updatedCards,
				})
			}
		})
	}

	filterChannelsByCategory := func(pool []string, cat string, isAdultPool bool) []string {
		if cat == "" || cat == CatAll {
			return pool
		}
		var matched []string
		for _, ch := range pool {
			norm := normalizeChannelName(ch)
			if p, ok := chanPresetMap[norm]; ok {
				if ChannelMatchesCategory(p, cat) {
					matched = append(matched, ch)
				}
			} else if isAdultPool && IsAdultCategory(cat) {
				// Custom user-added adult channel: keep eligible as fallback
				matched = append(matched, ch)
			}
		}
		if len(matched) == 0 {
			return pool
		}
		return matched
	}

	runTelegram := normMode == ModeTelegram || normMode == ModeAll
	runOpen := normMode == ModeTorrents || normMode == ModeAll

	// Plan all concrete jobs upfront so Progress.Total is 100% accurate.
	var tgTasks []chanTask
	hasMoreChannels := false
	tgBatchCap := 26
	if normMode == ModeAll {
		tgBatchCap = 18 // Keep unified search blazingly fast on Page 1
	}

	if runTelegram {
		if req.AdultMode == AdultOff || req.AdultMode == AdultMixed {
			chs := req.Channels
			if len(chs) == 0 {
				chs = DefaultConventionalChannelNames()
			}
			chs = filterChannelsByCategory(chs, category, false)
			picked, more := selectTieredChannels(chs, false, page, nextCursors, searchLangs, chanLangMap, tgBatchCap)
			tgTasks = append(tgTasks, picked...)
			if more {
				hasMoreChannels = true
			}
		}
		if req.AdultMode == AdultMixed || req.AdultMode == AdultOnly {
			achs := req.AdultChannels
			if len(achs) == 0 {
				achs = DefaultAdultChannelNames()
			}
			achs = filterChannelsByCategory(achs, category, true)
			picked, more := selectTieredChannels(achs, true, page, nextCursors, searchLangs, chanLangMap, tgBatchCap)
			tgTasks = append(tgTasks, picked...)
			if more {
				hasMoreChannels = true
			}
		}
	}

	// Tiered PanSou plugin scheduling (category-aware so plugins never pollute unrelated categories)
	var pluginsToRun []string
	hasMorePlugins := false
	usePlugins := runTelegram && req.AdultMode != AdultOnly && !IsAdultCategory(category) && searchSvc != nil && searchSvc.GetPluginManager() != nil
	if req.PluginsEnabled != nil && !*req.PluginsEnabled {
		usePlugins = false
	}
	if category == CatAudio {
		usePlugins = false
	}
	if usePlugins {
		var t1Plugs, t2Plugs []string
		allowSubset := pluginCategoryAllow[category]
		for _, p := range searchSvc.GetPluginManager().GetPlugins() {
			name := p.Name()
			if allowSubset != nil {
				if _, ok := allowSubset[name]; ok {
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

	// Plan all Open Engine jobs with strict category + adult sub-category routing
	var openJobs []openJob
	hasMoreOpen := false
	if runOpen {
		openJobs = buildOpenEngineJobs(ctx, client, kw, translatedQueries, searchLangs, page, req.AdultMode, category, pq.SiteFilters)
		if page < 8 && len(openJobs) > 0 {
			hasMoreOpen = true
		}
	}

	totalTasks := len(tgTasks) + len(openJobs)
	if usePlugins && len(pluginsToRun) > 0 {
		totalTasks++
	}
	if totalTasks == 0 {
		totalTasks = 1
	}

	var doneTasks atomic.Int32
	var sourcesHit atomic.Int32
	var anyNewCursor atomic.Bool

	emitProgress := func(stage string) {
		safeWriteSSE("progress", ProgressEvent{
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
		if len(cards) == 0 {
			return
		}
		// 0ms cache lookup for translations; uncached foreign cards queue asynchronously without blocking SSE
		var needTrans []FoldedCard
		if translateResults {
			cards, needTrans = ApplyCachedCardTranslations(transCfg, cards)
		}
		sourcesHit.Add(1)
		safeWriteSSE("batch", BatchEvent{
			Stage: stage,
			Cards: cards,
		})
		if len(needTrans) > 0 && asyncTranslator != nil {
			asyncTranslator.Submit(needTrans)
		}
	}

	emitProgress(fmt.Sprintf("第 %d 轮检索启动（共 %d 源）", page, totalTasks))

	var wg sync.WaitGroup

	// 1. Concurrent TG channel scraping with bounded concurrency + TTL cache + history cursor tracking
	if len(tgTasks) > 0 {
		sem := make(chan struct{}, 14)
		for _, t := range tgTasks {
			wg.Add(1)
			go func(task chanTask) {
				defer wg.Done()
				t0 := time.Now()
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
				cacheKey := fmt.Sprintf("tg|%s|%s|%s|%s|%s", tgBase, norm, strings.ToLower(searchKW), task.beforeMsgID, scrapeMode)
				items, oldestID, cached, err := defaultSourceCache.Do(cacheKey, req.BypassCache, func() ([]RawItem, string, error) {
					return ScrapeTGChannel(ctx, client, tgBase, task.name, searchKW, task.beforeMsgID, task.isAdult, scrapeMode, req.MaxPerChannel)
				})
				st := SourceStat{
					Name:      "@" + task.name,
					Kind:      "tg",
					Hits:      len(items),
					ElapsedMs: time.Since(t0).Milliseconds(),
					Cached:    cached,
				}
				if err != nil {
					st.Error = truncateRunes(err.Error(), 80)
				} else {
					cursorMu.Lock()
					if oldestID != "" && oldestID != task.beforeMsgID {
						nextCursors[norm] = oldestID
						anyNewCursor.Store(true)
					} else if task.beforeMsgID != "" {
						delete(nextCursors, norm)
					}
					cursorMu.Unlock()
					if len(items) > 0 {
						emitBatch("tg:"+task.name, items)
					}
				}
				recordStat(st)
			}(t)
		}
	}

	// 2. Tiered PanSou plugin aggregator
	if usePlugins && len(pluginsToRun) > 0 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			t0 := time.Now()
			stageName := fmt.Sprintf("plugins:T%d(%d)", page, len(pluginsToRun))
			defer func() {
				doneTasks.Add(1)
				emitProgress(stageName)
			}()
			resp, err := searchSvc.Search(kw, nil, 0, page > 1, "all", "plugin", pluginsToRun, nil, nil)
			if err != nil {
				recordStat(SourceStat{Name: stageName, Kind: "plugin", ElapsedMs: time.Since(t0).Milliseconds(), Error: truncateRunes(err.Error(), 80)})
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
			recordStat(SourceStat{Name: stageName, Kind: "plugin", Hits: len(raw), ElapsedMs: time.Since(t0).Milliseconds()})
			emitBatch("plugins", raw)
		}()
	}

	// 3. Open Multi-Language Torrents & Vertical Engines (bounded concurrency + TTL cache + telemetry)
	if len(openJobs) > 0 {
		openSem := make(chan struct{}, 10)
		for _, job := range openJobs {
			wg.Add(1)
			go func(j openJob) {
				defer wg.Done()
				t0 := time.Now()
				defer func() {
					doneTasks.Add(1)
					emitProgress(j.name)
				}()
				select {
				case openSem <- struct{}{}:
					defer func() { <-openSem }()
				case <-ctx.Done():
					return
				}
				items, _, cached, err := defaultSourceCache.Do(j.cacheKey, req.BypassCache, func() ([]RawItem, string, error) {
					res, e := j.fn()
					return res, "", e
				})
				st := SourceStat{
					Name:      j.name,
					Kind:      "open",
					Hits:      len(items),
					ElapsedMs: time.Since(t0).Milliseconds(),
					Cached:    cached,
				}
				if err != nil {
					st.Error = truncateRunes(err.Error(), 80)
				} else if len(items) > 0 {
					emitBatch(j.name, items)
				}
				recordStat(st)
			}(job)
		}
	}

	wg.Wait()

	// Wait for parallel async translation batches to flush, and guarantee Top-80 highest-ranked
	// foreign cards (first several screens!) are translated before finalizing the SSE stream.
	if asyncTranslator != nil {
		asyncTranslator.CloseAndWait()
		if topMissing := agg.TopUntranslatedCards(80); len(topMissing) > 0 && ctx.Err() == nil {
			// Run up to 4 parallel rescue batches for any top-ranked cards missed during burst traffic
			const chunkSz = 20
			var rescueWg sync.WaitGroup
			for i := 0; i < len(topMissing); i += chunkSz {
				end := i + chunkSz
				if end > len(topMissing) {
					end = len(topMissing)
				}
				chunk := topMissing[i:end]
				rescueWg.Add(1)
				go func(sub []FoldedCard) {
					defer rescueWg.Done()
					tr := TranslateCards(ctx, client, transCfg, sub)
					var patches []CardTranslationPatch
					for _, c := range tr {
						if c.TitleZh != "" {
							patches = append(patches, CardTranslationPatch{
								ID:           c.ID,
								TitleZh:      c.TitleZh,
								SnippetZh:    c.SnippetZh,
								TranslatedBy: c.TranslatedBy,
							})
						}
					}
					if len(patches) > 0 {
						updated := agg.ApplyTranslationPatches(patches)
						if req.SupportsPatch {
							safeWriteSSE("translate_patch", TranslatePatchEvent{Patches: patches})
						} else if len(updated) > 0 {
							safeWriteSSE("batch", BatchEvent{Stage: "translate:patch", Cards: updated})
						}
					}
				}(chunk)
			}
			rescueWg.Wait()
		}
	}

	// Sort telemetry: hits desc, then fastest first
	sort.Slice(sourceStats, func(i, j int) bool {
		if sourceStats[i].Hits != sourceStats[j].Hits {
			return sourceStats[i].Hits > sourceStats[j].Hits
		}
		if (sourceStats[i].Error == "") != (sourceStats[j].Error == "") {
			return sourceStats[i].Error == ""
		}
		return sourceStats[i].ElapsedMs < sourceStats[j].ElapsedMs
	})

	totalRaw, totalFolded, skippedSeen := agg.Stats()
	hasMore := hasMoreChannels || hasMorePlugins || hasMoreOpen || anyNewCursor.Load()
	safeWriteSSE("done", DoneEvent{
		Page:              page,
		TotalRaw:          totalRaw,
		TotalFolded:       totalFolded,
		SkippedSeen:       skippedSeen,
		ElapsedMs:         time.Since(start).Milliseconds(),
		SourcesHit:        int(sourcesHit.Load()),
		HasMore:           hasMore,
		NextCursors:       nextCursors,
		TranslatedQueries: translatedQueries,
		SourceStats:       sourceStats,
	})
	closeStream()
}

func buildOpenEngineJobs(
	ctx context.Context,
	client *http.Client,
	kw string,
	translatedQueries map[string]string,
	searchLangs []string,
	page int,
	adultMode AdultMode,
	category string,
	siteFilters []string,
) []openJob {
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
	if ruQuery == "" {
		ruQuery = enQuery // English software/game titles also index strongly on Rutor!
	}

	var jobs []openJob
	allowSite := func(name string) bool {
		if len(siteFilters) == 0 {
			return true
		}
		nl := strings.ToLower(name)
		for _, sf := range siteFilters {
			if strings.Contains(nl, sf) {
				return true
			}
		}
		return false
	}
	addJob := func(name, cacheKey string, fn func() ([]RawItem, error)) {
		if !allowSite(name) {
			return
		}
		jobs = append(jobs, openJob{name: name, cacheKey: cacheKey, fn: fn})
	}

	wantAdult := adultMode == AdultMixed || adultMode == AdultOnly || IsAdultCategory(category)
	wantConv := adultMode != AdultOnly && !IsAdultCategory(category)

	// 1. Multi-language meta-torrent indexes (Knaben + SolidTorrents + Nyaa / Sukebei)
	dedupQ := make(map[string]struct{})
	for _, lq := range queries {
		q := strings.TrimSpace(lq.query)
		if q == "" {
			continue
		}
		qKey := strings.ToLower(q)
		if _, dup := dedupQ[qKey]; dup {
			continue
		}
		dedupQ[qKey] = struct{}{}
		qCopy, lCopy := q, lq.lang

		addJob("open:knaben:"+lCopy, fmt.Sprintf("open|knaben|%s|%d|%s|%s", qKey, page, adultMode, category), func() ([]RawItem, error) {
			return SearchKnaben(ctx, client, qCopy, page, adultMode, category)
		})
		addJob("open:solidtorrents:"+lCopy, fmt.Sprintf("open|solid|%s|%d|%s|%s", qKey, page, adultMode, category), func() ([]RawItem, error) {
			return SearchSolidTorrents(ctx, client, qCopy, page, adultMode, category)
		})
		if wantConv {
			addJob("open:nyaa:"+lCopy, fmt.Sprintf("open|nyaa|%s|%d|%s", qKey, page, category), func() ([]RawItem, error) {
				return SearchNyaaRSS(ctx, client, qCopy, page, false, category)
			})
		}
		if wantAdult {
			addJob("open:sukebei:"+lCopy, fmt.Sprintf("open|sukebei|%s|%d|%s", qKey, page, category), func() ([]RawItem, error) {
				return SearchNyaaRSS(ctx, client, qCopy, page, true, category)
			})
		}
	}

	// 2. Conventional Vertical Engines (Software & Cracks / PC Games / Anime)
	if wantConv {
		if category == CatAll || category == CatSoftware {
			addJob("open:liteapks", fmt.Sprintf("open|liteapks|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
				return SearchWPResource(ctx, client, WPResourceSite{
					Label:       "LiteAPKs",
					Host:        "liteapks.com",
					Category:    CatSoftware,
					SnippetNote: "LiteAPKs 安卓 Mod/破解 APK",
					TitleSuffix: "[Mod APK]",
				}, enQuery, page)
			})
			addJob("open:apkvision", fmt.Sprintf("open|apkvision|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
				return SearchWPResource(ctx, client, WPResourceSite{
					Label:       "APKVision",
					Host:        "apkvision.org",
					Category:    CatSoftware,
					SnippetNote: "APKVision 安卓解锁/破解版",
				}, enQuery, page)
			})
			addJob("open:getintopc", fmt.Sprintf("open|getintopc|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
				return SearchWPResource(ctx, client, WPResourceSite{
					Label:       "GetIntoPC",
					Host:        "getintopc.com",
					Category:    CatSoftware,
					SnippetNote: "GetIntoPC Windows 破解软件直链",
				}, enQuery, page)
			})
			addJob("open:rutor:soft", fmt.Sprintf("open|rutor9|%s|%d", strings.ToLower(ruQuery), page), func() ([]RawItem, error) {
				return SearchRutor(ctx, client, ruQuery, page, 9)
			})
			addJob("open:github", fmt.Sprintf("open|github|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
				return SearchGitHubRepos(ctx, client, enQuery, page)
			})
			if page == 1 {
				addJob("open:fdroid", fmt.Sprintf("open|fdroid|%s", strings.ToLower(enQuery)), func() ([]RawItem, error) {
					return SearchFDroid(ctx, client, enQuery)
				})
			}
		}

		if category == CatAll || category == CatGames {
			addJob("open:fitgirl", fmt.Sprintf("open|fitgirl|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
				return SearchFitGirl(ctx, client, enQuery, page)
			})
			addJob("open:dodi", fmt.Sprintf("open|dodi|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
				return SearchWPGames(ctx, client, "DODI", "dodi-repacks.site", enQuery, page)
			})
			addJob("open:steamrip", fmt.Sprintf("open|steamrip|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
				return SearchWPGames(ctx, client, "SteamRIP", "steamrip.com", enQuery, page)
			})
			addJob("open:rutor:games", fmt.Sprintf("open|rutor8|%s|%d", strings.ToLower(ruQuery), page), func() ([]RawItem, error) {
				return SearchRutor(ctx, client, ruQuery, page, 8)
			})
		}

		if (category == CatAll || category == CatVideo) && page == 1 {
			addJob("open:mikan", fmt.Sprintf("open|mikan|%s", strings.ToLower(kw)), func() ([]RawItem, error) {
				return SearchMikanRSS(ctx, client, kw)
			})
		}
	}

	// 3. Adult & Adult Games Vertical Engines (strictly routed across all 5 adult sub-categories!)
	if wantAdult {
		wantAdultGames := category == CatAll || category == "adult" || category == CatAdultGames
		wantAdultJAV := category == CatAll || category == "adult" || category == CatAdultJAV
		wantAdultAnime := category == CatAll || category == "adult" || category == CatAdultAnime
		wantAdultManga := category == CatAll || category == "adult" || category == CatAdultManga
		wantAdultCos := category == CatAll || category == "adult" || category == CatAdultCosplay

		if wantAdultGames {
			addJob("open:ryuugames", fmt.Sprintf("open|ryuu|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
				return SearchWPResource(ctx, client, WPResourceSite{
					Label:       "RyuuGames",
					Host:        "www.ryuugames.com",
					Category:    CatAdultGames,
					IsAdult:     true,
					SnippetNote: "RyuuGames Galgame/汉化黄油直链",
				}, enQuery, page)
			})
			addJob("open:otomi", fmt.Sprintf("open|otomi|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
				return SearchWPResource(ctx, client, WPResourceSite{
					Label:       "Otomi-Games",
					Host:        "otomi-games.com",
					Category:    CatAdultGames,
					IsAdult:     true,
					SnippetNote: "Otomi-Games DLsite/RPGM 同人黄油",
				}, enQuery, page)
			})
			addJob("open:fapnation", fmt.Sprintf("open|fapnation|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
				return SearchWPResource(ctx, client, WPResourceSite{
					Label:       "Fap-Nation",
					Host:        "fap-nation.com",
					Category:    CatAdultGames,
					IsAdult:     true,
					SnippetNote: "Fap-Nation 欧美 3D SLG / Ren'Py 黄油",
				}, enQuery, page)
			})
			addJob("open:dikgames", fmt.Sprintf("open|dikgames|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
				return SearchWPResource(ctx, client, WPResourceSite{
					Label:       "DikGames",
					Host:        "dikgames.com",
					Category:    CatAdultGames,
					IsAdult:     true,
					SnippetNote: "DikGames PC/安卓双端 18+ 成人游戏",
				}, enQuery, page)
			})
			addJob("open:hgamefree", fmt.Sprintf("open|hgamefree|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
				return SearchWPResource(ctx, client, WPResourceSite{
					Label:       "HGameFree",
					Host:        "hgamefree.info",
					Category:    CatAdultGames,
					IsAdult:     true,
					SnippetNote: "HGameFree 日系 Galgame/RPGM 黄油",
				}, enQuery, page)
			})
			addJob("open:itch_nsfw", fmt.Sprintf("open|itch_nsfw|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
				return SearchItchNSFW(ctx, client, enQuery, page)
			})
			addJob("open:kemono:games", fmt.Sprintf("open|kemono|games|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
				return SearchKemonoFamily(ctx, client, "kemono.cr", "Kemono", CatAdultGames, enQuery, page)
			})
		}

		if wantAdultAnime {
			addJob("open:rule34video", fmt.Sprintf("open|r34v|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
				return SearchRule34Video(ctx, client, enQuery, page)
			})
			if !wantAdultGames {
				addJob("open:kemono:anime", fmt.Sprintf("open|kemono|anime|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
					return SearchKemonoFamily(ctx, client, "kemono.cr", "Kemono", CatAdultAnime, enQuery, page)
				})
			}
		}

		if wantAdultManga {
			addJob("open:nhentai", fmt.Sprintf("open|nhentai|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
				return SearchNHentaiMirror(ctx, client, enQuery, page)
			})
		}

		if wantAdultCos {
			addJob("open:coomer", fmt.Sprintf("open|coomer|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
				return SearchKemonoFamily(ctx, client, "coomer.st", "Coomer", CatAdultCosplay, enQuery, page)
			})
			addJob("open:cosplaytele", fmt.Sprintf("open|cosplaytele|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
				return SearchWPResource(ctx, client, WPResourceSite{
					Label:       "CosplayTele",
					Host:        "cosplaytele.com",
					Category:    CatAdultCosplay,
					IsAdult:     true,
					SnippetNote: "CosplayTele 高清二次元 18+ Cosplay 套图",
				}, enQuery, page)
			})
		}

		if wantAdultJAV {
			addJob("open:javdb", fmt.Sprintf("open|javdb|%s|%d", strings.ToLower(kw), page), func() ([]RawItem, error) {
				return SearchJavDB(ctx, client, kw, page)
			})
			addJob("open:javguru", fmt.Sprintf("open|javguru|%s|%d", strings.ToLower(enQuery), page), func() ([]RawItem, error) {
				return SearchWPResource(ctx, client, WPResourceSite{
					Label:       "Jav.Guru",
					Host:        "jav.guru",
					Category:    CatAdultJAV,
					IsAdult:     true,
					SnippetNote: "Jav.Guru JAV/FC2 无码高清",
				}, enQuery, page)
			})
		}
	}

	return jobs
}
