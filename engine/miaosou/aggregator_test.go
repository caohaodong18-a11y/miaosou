package miaosou

import (
	"strings"
	"testing"
	"time"
)

func TestTriStateAdultIsolationInvariant(t *testing.T) {
	regular := RawItem{Title: "沙丘2 4K 蓝光原盘", Channel: "Quark_Movies", IsAdult: false, Links: []ResourceLink{{Type: "quark", URL: "https://pan.quark.cn/s/abc123"}}}
	adult := RawItem{Title: "里区精选合集", Channel: "acg_r18_archive", IsAdult: true, Links: []ResourceLink{{Type: "magnet", URL: "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567"}}}

	// 1. Default off: strictly blocks adult items
	off := NewFilterConfig(AdultOff, nil, nil)
	if !off.Allow(regular) {
		t.Fatal("AdultOff must allow regular items")
	}
	if off.Allow(adult) {
		t.Fatal("AdultOff must reject adult items")
	}

	// 2. Single tap mixed: allows both
	mixed := NewFilterConfig(AdultMixed, nil, nil)
	if !mixed.Allow(regular) || !mixed.Allow(adult) {
		t.Fatal("AdultMixed must allow both regular and adult items")
	}

	// 3. Double tap only: strictly rejects regular items
	only := NewFilterConfig(AdultOnly, nil, nil)
	if only.Allow(regular) {
		t.Fatal("AdultOnly must reject regular items")
	}
	if !only.Allow(adult) {
		t.Fatal("AdultOnly must allow adult items")
	}
}

func TestAdAndBlacklistPurification(t *testing.T) {
	f := NewFilterConfig(AdultOff, []string{"@SpamChan"}, []string{"求赞助", `/VIP\d+免费领/`})

	if f.Allow(RawItem{Title: "澳门新葡京 首存送彩金", Channel: "Quark_Movies"}) {
		t.Fatal("built-in ad filter must block gambling spam")
	}
	if f.Allow(RawItem{Title: "正常影视", Channel: "spamchan"}) {
		t.Fatal("channel blacklist must be case-insensitive and strip @")
	}
	if f.Allow(RawItem{Title: "正常软件", Snippet: "加群求赞助解锁", Channel: "AppPie"}) {
		t.Fatal("custom keyword filter must block matching snippet")
	}
	if f.Allow(RawItem{Title: "VIP99免费领 影视合集", Channel: "AppPie"}) {
		t.Fatal("custom regex filter must block matching title")
	}
	if !f.Allow(RawItem{Title: "Clash Meta 安卓最新版", Channel: "AppPie"}) {
		t.Fatal("clean item should pass")
	}
}

func TestMultiChannelFoldingAndDedup(t *testing.T) {
	agg := NewFoldingAggregator(NewFilterConfig(AdultOff, nil, nil))
	now := time.Now()

	batch1 := agg.Ingest([]RawItem{
		{
			Title:    "【夸克】流浪地球2 4K HDR",
			Snippet:  "科幻大片",
			Kind:     "pan",
			Channel:  "Quark_Movies",
			Source:   "tg:Quark_Movies",
			Datetime: now.Add(-2 * time.Hour),
			Links:    []ResourceLink{{Type: "quark", URL: "https://pan.quark.cn/s/aaaa1111"}},
		},
	})
	if len(batch1) != 1 || batch1[0].SourceCount != 1 {
		t.Fatalf("expected 1 card with 1 source, got %+v", batch1)
	}

	// Same work posted by another channel with different quality tags & another cloud drive
	batch2 := agg.Ingest([]RawItem{
		{
			Title:    "[阿里云盘] 流浪地球2 (2160p Remux)",
			Snippet:  "蓝光原盘高码率分享，附夸克和阿里双链",
			Kind:     "pan",
			Channel:  "Aliyun_4K_Movies",
			Source:   "tg:Aliyun_4K_Movies",
			Datetime: now,
			Links: []ResourceLink{
				{Type: "quark", URL: "https://pan.quark.cn/s/aaaa1111", Password: "8888"},
				{Type: "aliyun", URL: "https://www.alipan.com/s/bbbb2222"},
			},
		},
	})
	if len(batch2) != 1 {
		t.Fatalf("expected resources to fold into 1 card, got %d", len(batch2))
	}
	card := batch2[0]
	if card.SourceCount != 2 || len(card.Channels) != 2 {
		t.Fatalf("expected 2 folded channels, got count=%d channels=%v", card.SourceCount, card.Channels)
	}
	if len(card.Links) != 2 {
		t.Fatalf("expected 2 deduplicated links, got %d", len(card.Links))
	}
	// Verify password backfill on existing duplicate URL
	foundPwd := false
	for _, l := range card.Links {
		if l.Type == "quark" && l.Password == "8888" {
			foundPwd = true
		}
	}
	if !foundPwd {
		t.Fatal("expected password backfill on deduplicated quark link")
	}
}

func TestParseTGChannelHTML(t *testing.T) {
	sample := `
	<div class="tgme_widget_message_wrap">
	  <div class="tgme_widget_message" data-post="AppPie/4096">
	    <div class="tgme_widget_message_text">
	      名称：喵映 Nekoview v1.9.4<br/>
	      夸克网盘：<a href="https://pan.quark.cn/s/xyz999">https://pan.quark.cn/s/xyz999</a> 提取码：miao<br/>
	      项目地址：<a href="https://github.com/example/nekoview">GitHub</a> #安卓软件 #播放器
	    </div>
	    <a class="tgme_widget_message_photo_wrap" style="background-image:url('https://cdn4.telesco.pe/file/test.jpg')"></a>
	    <time class="time" datetime="2026-12-28T10:00:00+00:00"></time>
	  </div>
	</div>`

	items, err := ParseTGChannelHTML(strings.NewReader(sample), "AppPie", false, ModePosts, 10)
	if err != nil {
		t.Fatalf("ParseTGChannelHTML error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 parsed post, got %d", len(items))
	}
	it := items[0]
	if it.PostURL != "https://t.me/AppPie/4096" {
		t.Fatalf("unexpected postURL: %s", it.PostURL)
	}
	if len(it.Links) != 2 {
		t.Fatalf("expected 2 links (quark + github), got %+v", it.Links)
	}
	if it.Links[0].Password != "miao" {
		t.Fatalf("expected password 'miao', got %q", it.Links[0].Password)
	}
	if len(it.Images) != 1 || len(it.Tags) != 2 {
		t.Fatalf("expected 1 image and 2 tags, got imgs=%v tags=%v", it.Images, it.Tags)
	}
}

func TestStrictMatchAndSeenExclusion(t *testing.T) {
	// Page 1: strict match drops off-topic fallback posts
	agg1 := NewFoldingAggregatorWithOptions(NewFilterConfig(AdultOff, nil, nil), AggregatorOptions{
		Keyword:     "流浪地球",
		StrictMatch: true,
		SortBy:      "relevance",
	})
	p1 := agg1.Ingest([]RawItem{
		{Title: "流浪地球2 4K原盘", Channel: "Quark_Movies", Kind: "pan", Links: []ResourceLink{{Type: "quark", URL: "https://pan.quark.cn/s/wde2"}}},
		{Title: "黑盒子 2025 全集", Snippet: "完全无关的默认贴", Channel: "Quark_Movies", Kind: "pan", Links: []ResourceLink{{Type: "quark", URL: "https://pan.quark.cn/s/other"}}},
	})
	if len(p1) != 1 || !strings.Contains(p1[0].Title, "流浪地球") {
		t.Fatalf("strict match must keep only matching items, got %+v", p1)
	}

	// Page 2: passing seen_ids and seen_urls must guarantee zero duplicates
	agg2 := NewFoldingAggregatorWithOptions(NewFilterConfig(AdultOff, nil, nil), AggregatorOptions{
		Keyword:     "流浪地球",
		StrictMatch: true,
		SeenIDs:     []string{p1[0].ID},
		SeenURLs:    []string{"https://pan.quark.cn/s/wde2"},
	})
	p2 := agg2.Ingest([]RawItem{
		{Title: "流浪地球2 4K原盘", Channel: "Quark_Movies", Kind: "pan", Links: []ResourceLink{{Type: "quark", URL: "https://pan.quark.cn/s/wde2"}}},
		{Title: "流浪地球1 2019 蓝光典藏", Channel: "Aliyun_4K_Movies", Kind: "pan", Links: []ResourceLink{{Type: "aliyun", URL: "https://www.alipan.com/s/wde1"}}},
	})
	if len(p2) != 1 || !strings.Contains(p2[0].Title, "流浪地球1") {
		t.Fatalf("expected only unseen page-2 card, got %+v", p2)
	}
	_, _, skipped := agg2.Stats()
	if skipped != 1 {
		t.Fatalf("expected skippedSeen=1, got %d", skipped)
	}
}

func TestParseTGChannelHTMLWithCursor(t *testing.T) {
	sample := `
	<div class="tgme_widget_message_wrap">
	  <div class="tgme_widget_message" data-post="Quark_Movies/5002">
	    <div class="tgme_widget_message_text">流浪地球2 https://pan.quark.cn/s/aaa</div>
	  </div>
	  <div class="tgme_widget_message" data-post="Quark_Movies/4980">
	    <div class="tgme_widget_message_text">流浪地球1 https://pan.quark.cn/s/bbb</div>
	  </div>
	</div>`
	items, oldest, err := ParseTGChannelHTMLWithCursor(strings.NewReader(sample), "Quark_Movies", false, ModePan, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 2 || oldest != "4980" {
		t.Fatalf("expected 2 items and oldest cursor 4980, got len=%d oldest=%q", len(items), oldest)
	}
}
