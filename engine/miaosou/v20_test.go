package miaosou

import (
	"context"
	"encoding/base32"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestClassifierAndCategoryIsolationInvariants(t *testing.T) {
	cases := []struct {
		name         string
		item         RawItem
		wantCat      string
		wantAdult    bool
		reqCat       string
		wantAccepted bool
	}{
		{
			name: "cracked photoshop belongs to software",
			item: RawItem{
				Title:      "Adobe Photoshop 2024 v25.5.16.0 Pre-Activated + Crack",
				Source:     "open:solidtorrents",
				SourceSite: "SolidTorrents",
			},
			wantCat:      CatSoftware,
			wantAdult:    false,
			reqCat:       CatSoftware,
			wantAccepted: true,
		},
		{
			name: "bluray movie rejected when software requested",
			item: RawItem{
				Title:   "Oppenheimer 2023 2160p BluRay REMUX HEVC 双语字幕",
				Snippet: "4K 蓝光原盘",
				Source:  "tg:Quark_Movies",
			},
			wantCat:      CatVideo,
			wantAdult:    false,
			reqCat:       CatSoftware,
			wantAccepted: false,
		},
		{
			name: "fitgirl pc game rejected when software requested",
			item: RawItem{
				Title:      "Elden Ring Shadow of the Erdtree [FitGirl Repack]",
				Source:     "open:fitgirl",
				SourceSite: "FitGirl",
			},
			wantCat:      CatGames,
			wantAdult:    false,
			reqCat:       CatSoftware,
			wantAccepted: false,
		},
		{
			name: "dlsite rpgm game classified as adult_games",
			item: RawItem{
				Title:      "Inju no Meikyuu [V261218] [RJ01499436] RPGM",
				Source:     "open:otomi-games",
				SourceSite: "Otomi-Games",
				IsAdult:    true,
			},
			wantCat:      CatAdultGames,
			wantAdult:    true,
			reqCat:       CatAdultGames,
			wantAccepted: true,
		},
		{
			name: "jav fc2 item rejected when adult_games requested",
			item: RawItem{
				Title:      "[FC2-PPV-5022326] Uncensored Nurse JAV",
				Source:     "open:jav.guru",
				SourceSite: "Jav.Guru",
				IsAdult:    true,
			},
			wantCat:      CatAdultJAV,
			wantAdult:    true,
			reqCat:       CatAdultGames,
			wantAccepted: false,
		},
		{
			name: "jav item accepted when adult_jav requested",
			item: RawItem{
				Title:      "SSIS-531 中文字幕 无码破解",
				Source:     "open:javdb",
				SourceSite: "JavDB",
				IsAdult:    true,
			},
			wantCat:      CatAdultJAV,
			wantAdult:    true,
			reqCat:       CatAdultJAV,
			wantAccepted: true,
		},
		{
			name: "flac lossless album classified as audio",
			item: RawItem{
				Title:  "Jay Chou Complete Discography FLAC 24bit Hi-Res 无损专辑",
				Source: "tg:paulsnote",
			},
			wantCat:      CatAudio,
			wantAdult:    false,
			reqCat:       CatAudio,
			wantAccepted: true,
		},
		{
			name: "coomer onlyfans pack classified as adult_cosplay",
			item: RawItem{
				Title:      "Genshin Raiden Shogun Lewd Photoshoot Set",
				Source:     "open:coomer",
				SourceSite: "Coomer",
				Category:   CatAdultCosplay,
				IsAdult:    true,
			},
			wantCat:      CatAdultCosplay,
			wantAdult:    true,
			reqCat:       CatAdultCosplay,
			wantAccepted: true,
		},
		{
			name: "nhentai doujinshi classified as adult_manga and rejected in adult_games",
			item: RawItem{
				Title:      "[Chinese] [Full Colour] Hentai Seitokaichou Hen",
				Source:     "open:nhentai",
				SourceSite: "NHentai",
				Category:   CatAdultManga,
				IsAdult:    true,
			},
			wantCat:      CatAdultManga,
			wantAdult:    true,
			reqCat:       CatAdultGames,
			wantAccepted: false,
		},
		{
			name: "rule34video classified as adult_anime",
			item: RawItem{
				Title:      "Genshin 3D Blender Animation 60fps",
				Source:     "open:rule34video",
				SourceSite: "Rule34Video",
				Category:   CatAdultAnime,
				IsAdult:    true,
			},
			wantCat:      CatAdultAnime,
			wantAdult:    true,
			reqCat:       CatAdultAnime,
			wantAccepted: true,
		},
		{
			name: "russian fashion pdf rejected when games requested",
			item: RawItem{
				Title:      "Грейвс-PRADA.История модного дома-2023.a4.pdf",
				Source:     "open:solidtorrents",
				SourceSite: "SolidTorrents",
				Category:   CatGames,
			},
			wantCat:      CatBooks,
			wantAdult:    false,
			reqCat:       CatGames,
			wantAccepted: false,
		},
		{
			name: "fap-nation 3d slg classified as adult_games",
			item: RawItem{
				Title:      "Summer Memories v0.85 Final",
				Source:     "open:fap-nation",
				SourceSite: "Fap-Nation",
				Category:   CatAdultGames,
				IsAdult:    true,
			},
			wantCat:      CatAdultGames,
			wantAdult:    true,
			reqCat:       CatAdultGames,
			wantAccepted: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cls := ClassifyItem(tc.item)
			if cls.Category != tc.wantCat {
				t.Fatalf("got category %q, want %q (conf=%.2f)", cls.Category, tc.wantCat, cls.Confidence)
			}
			if cls.IsAdult != tc.wantAdult {
				t.Fatalf("got isAdult=%v, want %v", cls.IsAdult, tc.wantAdult)
			}
			accepted := MatchesRequestedCategory(tc.reqCat, cls)
			if accepted != tc.wantAccepted {
				t.Fatalf("MatchesRequestedCategory(%q) = %v, want %v (cls=%+v)", tc.reqCat, accepted, tc.wantAccepted, cls)
			}
		})
	}
}

func TestAdultLeakageBlockedWhenAdultOff(t *testing.T) {
	agg := NewFoldingAggregatorWithOptions(NewFilterConfig(AdultOff, nil, nil), AggregatorOptions{
		Keyword:     "rpg",
		Category:    CatGames,
		StrictMatch: true,
	})
	cards := agg.Ingest([]RawItem{
		{
			Title:   "Eroge RPG Maker [RJ01234567] 汉化黄油",
			Snippet: "F95zone 成人游戏",
			IsAdult: false, // Even if upstream forgot IsAdult flag!
			Source:  "tg:random_chan",
			Links:   []ResourceLink{{Type: "gofile", URL: "https://gofile.io/d/abc123"}},
		},
		{
			Title:      "Elden Ring Action RPG [FitGirl Repack]",
			Source:     "open:fitgirl",
			SourceSite: "FitGirl",
			IsAdult:    false,
			Links:      []ResourceLink{{Type: "magnet", URL: "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567"}},
		},
	})
	if len(cards) != 1 || !strings.Contains(cards[0].Title, "Elden Ring") {
		t.Fatalf("expected adult item blocked even when upstream omitted IsAdult; got %+v", cards)
	}
}

func TestInfoHashAndPanShareIDFingerprintFolding(t *testing.T) {
	rawHex := "ba7015b540a66a362b092dd42c03a074280ca60b"
	rawBytes, _ := hex.DecodeString(rawHex)
	b32Hash := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(rawBytes)

	agg := NewFoldingAggregatorWithOptions(NewFilterConfig(AdultOff, nil, nil), AggregatorOptions{
		Keyword:     "photoshop",
		StrictMatch: true,
	})

	// Two completely different titles from different sites sharing the exact same torrent InfoHash (hex vs base32)
	cards := agg.Ingest([]RawItem{
		{
			Title:      "Adobe Photoshop 2024 v25.5.16.0 Final + Crack",
			Source:     "open:solidtorrents",
			SourceSite: "SolidTorrents",
			Channel:    "SolidTorrents",
			Seeders:    42,
			Links:      []ResourceLink{{Type: "magnet", URL: "magnet:?xt=urn:btih:" + strings.ToUpper(rawHex)}},
		},
		{
			Title:      "Photoshop.2024.PreActivated.Win64.Repack",
			Source:     "open:knaben:1337x",
			SourceSite: "1337x",
			Channel:    "1337x",
			Seeders:    128,
			Links:      []ResourceLink{{Type: "magnet", URL: "magnet:?xt=urn:btih:" + b32Hash}},
		},
	})

	if len(cards) != 1 {
		t.Fatalf("expected 1 folded card by normalized InfoHash, got %d", len(cards))
	}
	if cards[0].SourceCount != 2 {
		t.Fatalf("expected SourceCount=2, got %d", cards[0].SourceCount)
	}
	if cards[0].Seeders != 128 {
		t.Fatalf("expected max seeders=128 preserved, got %d", cards[0].Seeders)
	}

	// Same Gofile share across two differently titled posts must also fold together
	cards2 := agg.Ingest([]RawItem{
		{
			Title:   "Photoshop Plugin Pack A",
			Source:  "tg:chanA",
			Channel: "chanA",
			Links:   []ResourceLink{{Type: "gofile", URL: "https://gofile.io/d/XyZ987"}},
		},
		{
			Title:   "PS 滤镜合集 破解版 Photoshop",
			Source:  "tg:chanB",
			Channel: "chanB",
			Links:   []ResourceLink{{Type: "gofile", URL: "https://gofile.io/d/XyZ987"}},
		},
	})
	if len(cards2) != 1 || cards2[0].SourceCount != 2 {
		t.Fatalf("expected Gofile shareID cross-title folding, got %+v", cards2)
	}
}

func TestJapaneseKanjiHeavyAndShortForeignDetection(t *testing.T) {
	// Kanji-heavy Japanese titles with only 1-2 Hiragana must be classified as "ja", NOT "zh"
	for _, jaTitle := range []string{
		"人妻不倫旅行 温泉宿での密会",
		"【無修正】学園催眠隷属の放課後",
		"春孕ノ巫女リゼット Ver.1.00",
		"魔女狩りRPG",
	} {
		if got := DetectTextLang(jaTitle); got != "ja" {
			t.Fatalf("DetectTextLang(%q) = %q, want ja", jaTitle, got)
		}
		if !NeedsChineseTranslation(jaTitle, "Sukebei · 1.2 GB · 做种 80") {
			t.Fatalf("NeedsChineseTranslation(%q) should be true even with Chinese snippet", jaTitle)
		}
	}
	// Short English title with Chinese open-engine metadata snippet must still require translation
	if !NeedsChineseTranslation("Summer RPG", "Otomi-Games DLsite/RPGM 同人黄油 · 1.2 GB") {
		t.Fatal("short English title must not be masked by Chinese metadata snippet")
	}
	// Pure Chinese title with Chinese snippet should NOT require translation
	if NeedsChineseTranslation("夸克网盘 4K 蓝光原盘 电影合集", "夸克网盘资源分享") {
		t.Fatal("pure Chinese card should not require translation")
	}
}

func TestExcludeAndSiteQueryOperators(t *testing.T) {
	pq := ParseSearchQuery("photoshop -教程 -壁纸 site:solidtorrents")
	if pq.CleanQuery != "photoshop" {
		t.Fatalf("unexpected clean query: %q", pq.CleanQuery)
	}
	if len(pq.ExcludeTerms) != 2 || pq.ExcludeTerms[0] != "教程" || pq.ExcludeTerms[1] != "壁纸" {
		t.Fatalf("unexpected exclude terms: %+v", pq.ExcludeTerms)
	}
	if len(pq.SiteFilters) != 1 || pq.SiteFilters[0] != "solidtorrents" {
		t.Fatalf("unexpected site filters: %+v", pq.SiteFilters)
	}

	agg := NewFoldingAggregatorWithOptions(NewFilterConfig(AdultOff, nil, nil), AggregatorOptions{
		Keyword:     "photoshop -教程 site:solidtorrents",
		StrictMatch: true,
	})
	cards := agg.Ingest([]RawItem{
		{Title: "Photoshop 2024 零基础教程", Source: "open:solidtorrents", SourceSite: "SolidTorrents", Links: []ResourceLink{{Type: "direct", URL: "https://a.test/1"}}},
		{Title: "Photoshop 2024 Crack", Source: "open:knaben", SourceSite: "Knaben", Links: []ResourceLink{{Type: "direct", URL: "https://a.test/2"}}},
		{Title: "Photoshop 2024 Pre-Activated", Source: "open:solidtorrents", SourceSite: "SolidTorrents", Links: []ResourceLink{{Type: "direct", URL: "https://a.test/3"}}},
	})
	if len(cards) != 1 || !strings.Contains(cards[0].Title, "Pre-Activated") {
		t.Fatalf("expected only SolidTorrents non-教程 card, got %+v", cards)
	}
}

func TestSharedTransportPoolAndSourceCacheSingleFlight(t *testing.T) {
	c1 := BuildHTTPClient("http://127.0.0.1:50100", 5*time.Second)
	c2 := BuildHTTPClient("http://127.0.0.1:50100", 15*time.Second)
	if c1.Transport != c2.Transport {
		t.Fatal("expected identical proxy to reuse exact same *http.Transport instance")
	}

	cache := NewSourceResultCache(16, time.Minute)
	var calls atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			items, _, _, err := cache.Do("k1", false, func() ([]RawItem, string, error) {
				calls.Add(1)
				time.Sleep(25 * time.Millisecond)
				return []RawItem{{Title: "cached-item"}}, "cur1", nil
			})
			if err != nil || len(items) != 1 {
				t.Errorf("unexpected cache result: err=%v len=%d", err, len(items))
			}
		}()
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("expected single-flight deduplication to invoke upstream 1 time, got %d", calls.Load())
	}

	// Second call must hit cache immediately
	_, cur, hit, err := cache.Do("k1", false, func() ([]RawItem, string, error) {
		calls.Add(1)
		return nil, "", nil
	})
	if err != nil || !hit || cur != "cur1" || calls.Load() != 1 {
		t.Fatalf("expected immediate cache hit; hit=%v cur=%q calls=%d", hit, cur, calls.Load())
	}
}

func TestAsyncMicroBatchTranslatorCoalescing(t *testing.T) {
	var llmCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		llmCalls.Add(1)
		var req struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		var batch []llmCardItem
		_ = json.Unmarshal([]byte(req.Messages[len(req.Messages)-1].Content), &batch)
		for i := range batch {
			batch[i].T = "中文译文: " + batch[i].T
		}
		outJSON, _ := json.Marshal(batch)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"content": string(outJSON)}},
			},
		})
	}))
	defer srv.Close()

	var patchCount atomic.Int32
	cfg := TranslatorConfig{
		Mode:    "llm",
		BaseURL: srv.URL,
		APIKey:  "test-key",
		Model:   "test-micro-model",
	}
	worker := NewAsyncMicroBatchTranslator(context.Background(), srv.Client(), cfg, func(patches []CardTranslationPatch, _ []FoldedCard) {
		patchCount.Add(int32(len(patches)))
	})

	// Simulate 6 separate sources arriving within 30ms — should coalesce into ONE single LLM call!
	for i := 0; i < 6; i++ {
		worker.Submit([]FoldedCard{{
			ID:      "async-card-" + string(rune('a'+i)),
			Title:   "Adobe Premiere Pro 2025 Pre-Activated Edition #" + string(rune('A'+i)),
			Snippet: "Full cracked software package for Windows x64",
		}})
	}
	worker.CloseAndWait()

	if patchCount.Load() != 6 {
		t.Fatalf("expected 6 translated patches, got %d", patchCount.Load())
	}
	if llmCalls.Load() != 1 {
		t.Fatalf("expected 6 separate submissions to coalesce into 1 LLM call, got %d", llmCalls.Load())
	}
}

func TestPresetCatalogHygieneAndMultiCategoryRouting(t *testing.T) {
	presets := DefaultPresetChannels()
	if len(presets) < 360 {
		t.Fatalf("expected >=360 verified presets, got %d", len(presets))
	}
	seen := make(map[string]struct{}, len(presets))
	presetMap := ChannelPresetMap()
	for _, p := range presets {
		k := normalizeChannelName(p.Username)
		if _, dup := seen[k]; dup {
			t.Fatalf("duplicate preset channel: %s", p.Username)
		}
		seen[k] = struct{}{}
		if p.IsAdult && !IsAdultCategory(p.Category) {
			t.Fatalf("adult channel @%s has non-adult primary category %q", p.Username, p.Category)
		}
	}

	// Verify dual-category cracked software/game channel matches BOTH software & games
	ldapk, ok := presetMap["ldapk"]
	if !ok {
		t.Fatal("expected @LDAPK in preset catalog")
	}
	if !ChannelMatchesCategory(ldapk, CatSoftware) || !ChannelMatchesCategory(ldapk, CatGames) {
		t.Fatalf("@LDAPK should match both software and games: %+v", ldapk)
	}

	// Verify adult sub-category separation (XHGame in adult_games, fc2_share in adult_jav, NOT vice versa)
	if !ChannelMatchesCategory(presetMap["xhgame"], CatAdultGames) {
		t.Fatal("@XHGame must match adult_games")
	}
	if ChannelMatchesCategory(presetMap["fc2_share"], CatAdultGames) {
		t.Fatal("@fc2_share must NOT match adult_games")
	}
	if !ChannelMatchesCategory(presetMap["fc2_share"], CatAdultJAV) {
		t.Fatal("@fc2_share must match adult_jav")
	}
}

func BenchmarkParseTGChannelHTML(b *testing.B) {
	var sb strings.Builder
	sb.WriteString(`<html><body>`)
	for i := 0; i < 20; i++ {
		sb.WriteString(`<div class="tgme_widget_message_wrap"><div class="tgme_widget_message" data-post="AppPie/100` + string(rune('0'+i%10)) + `"><div class="tgme_widget_message_text">Adobe Photoshop 2025 v26.0 破解版<br/>免激活绿色版<br/><a href="https://pan.quark.cn/s/AbCdEf1234">夸克网盘</a> 提取码: 9527</div><time class="time" datetime="2026-12-28T10:00:00+00:00"></time></div></div>`)
	}
	sb.WriteString(`</body></html>`)
	htmlPayload := sb.String()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, _, err := ParseTGChannelHTMLWithCursor(strings.NewReader(htmlPayload), "AppPie", false, ModePosts, 25)
		if err != nil || len(items) != 20 {
			b.Fatalf("parse failed: err=%v len=%d", err, len(items))
		}
	}
}
