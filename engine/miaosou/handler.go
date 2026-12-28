package miaosou

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"pansou/service"
)

const EngineVersion = "1.0.2-miaosou"

// RegisterRoutes mounts MiaoSou v2 streaming, discovery, presets, and runtime-config APIs.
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

func handleStreamSearch(c *gin.Context, searchSvc *service.SearchService, req StreamRequest) {
	kw := strings.TrimSpace(req.Keyword)
	if kw == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "kw is required"})
		return
	}
	if req.Mode == "" {
		req.Mode = ModePan
	}
	if req.AdultMode == "" {
		req.AdultMode = AdultOff
	}

	// Prepare SSE headers (disable proxy/middleware buffering)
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
	ctx, cancel := context.WithTimeout(c.Request.Context(), 22*time.Second)
	defer cancel()

	client := BuildHTTPClient(req.ProxyURL, 10*time.Second)
	tgBase := ResolveTGBaseURL(req.TGMirror)
	filter := NewFilterConfig(req.AdultMode, req.BlockedChannels, req.BlockedKeywords)
	agg := NewFoldingAggregator(filter, kw)

	var writeMu sync.Mutex
	var doneTasks atomic.Int32
	var sourcesHit atomic.Int32

	// Determine target channel pools strictly respecting AdultMode
	type chanTask struct {
		name    string
		isAdult bool
	}
	var tasks []chanTask

	if req.Mode == ModePan || req.Mode == ModePosts {
		if req.AdultMode == AdultOff || req.AdultMode == AdultMixed {
			chs := req.Channels
			if len(chs) == 0 {
				chs = DefaultConventionalChannelNames()
			}
			for _, ch := range chs {
				tasks = append(tasks, chanTask{name: ch, isAdult: false})
			}
		}
		if req.AdultMode == AdultMixed || req.AdultMode == AdultOnly {
			achs := req.AdultChannels
			if len(achs) == 0 {
				achs = DefaultAdultChannelNames()
			}
			for _, ch := range achs {
				tasks = append(tasks, chanTask{name: ch, isAdult: true})
			}
		}
	}

	usePlugins := req.Mode == ModePan && req.AdultMode != AdultOnly && searchSvc != nil
	if req.PluginsEnabled != nil && !*req.PluginsEnabled {
		usePlugins = false
	}

	totalTasks := len(tasks)
	if usePlugins {
		totalTasks++
	}
	if req.Mode == ModeDiscover {
		totalTasks += 5 // bing, ddg, yandex, tgstat, tggraph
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
			sourcesHit.Add(1)
			writeSSE(w, flusher, &writeMu, "batch", BatchEvent{
				Stage: stage,
				Cards: cards,
			})
		}
	}

	emitProgress("starting")

	var wg sync.WaitGroup

	// 1. Concurrent TG channel scraping with bounded concurrency semaphore
	if len(tasks) > 0 {
		sem := make(chan struct{}, 10)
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
				items, err := ScrapeTGChannel(ctx, client, tgBase, task.name, kw, task.isAdult, req.Mode, req.MaxPerChannel)
				if err == nil && len(items) > 0 {
					emitBatch("tg:"+task.name, items)
				}
			}(t)
		}
	}

	// 2. PanSou built-in plugin aggregator (only for ModePan when AdultMode != only)
	if usePlugins {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				doneTasks.Add(1)
				emitProgress("plugins")
			}()
			resp, err := searchSvc.Search(kw, nil, 0, false, "all", "plugin", nil, nil, nil)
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

	// 3. Web discovery mode (Bing, DuckDuckGo, Yandex, TGStat)
	if req.Mode == ModeDiscover {
		discoverAdult := req.AdultMode == AdultOnly
		discoverQuery := kw
		if discoverAdult && !strings.Contains(strings.ToLower(kw), "nsfw") && !strings.Contains(kw, "18") {
			discoverQuery = kw + " 18+"
		}
		discoverers := []struct {
			name string
			fn   func(context.Context, *http.Client, string, bool) ([]RawItem, error)
		}{
			{"discover:bing", DiscoverBing},
			{"discover:ddg", DiscoverDuckDuckGo},
			{"discover:yandex", DiscoverYandex},
			{"discover:tgstat", DiscoverTGStat},
		}
		for _, d := range discoverers {
			wg.Add(1)
			go func(name string, fn func(context.Context, *http.Client, string, bool) ([]RawItem, error)) {
				defer wg.Done()
				defer func() {
					doneTasks.Add(1)
					emitProgress(name)
				}()
				items, err := fn(ctx, client, discoverQuery, discoverAdult)
				if err == nil && len(items) > 0 {
					emitBatch(name, items)
				}
			}(d.name, d.fn)
		}
		// Also mine related & newly mentioned public channels directly from TG graph
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				doneTasks.Add(1)
				emitProgress("discover:tggraph")
			}()
			seeds := req.Channels
			if discoverAdult {
				seeds = req.AdultChannels
				if len(seeds) == 0 {
					seeds = DefaultAdultChannelNames()
				}
			}
			items, err := DiscoverFromTGGraph(ctx, client, tgBase, kw, seeds, discoverAdult)
			if err == nil && len(items) > 0 {
				emitBatch("discover:tggraph", items)
			}
		}()
	}

	wg.Wait()

	totalRaw, totalFolded := agg.Stats()
	writeSSE(w, flusher, &writeMu, "done", DoneEvent{
		TotalRaw:    totalRaw,
		TotalFolded: totalFolded,
		ElapsedMs:   time.Since(start).Milliseconds(),
		SourcesHit:  int(sourcesHit.Load()),
	})
}
