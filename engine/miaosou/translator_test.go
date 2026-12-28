package miaosou

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestDetectTextLangAndTermProtection(t *testing.T) {
	if got := DetectTextLang("艾尔登法环 黄金树幽影 破解版"); got != "zh" {
		t.Fatalf("expected zh, got %s", got)
	}
	if got := DetectTextLang("Elden Ring Shadow of the Erdtree v1.16 [FitGirl Repack]"); got != "en" {
		t.Fatalf("expected en, got %s", got)
	}
	if got := DetectTextLang("エルデンリング ダウンロード版"); got != "ja" {
		t.Fatalf("expected ja, got %s", got)
	}
	if got := DetectTextLang("Скачать взломанную игру для ПК"); got != "ru" {
		t.Fatalf("expected ru, got %s", got)
	}

	orig := "Elden Ring v1.16 [FitGirl Repack] FC2-PPV-123456 NSP 1080p"
	prot, tokens := protectTerms(orig)
	if strings.Contains(prot, "FitGirl") || strings.Contains(prot, "FC2-PPV-123456") || strings.Contains(prot, "v1.16") {
		t.Fatalf("expected protected terms to be tokenized, got %q", prot)
	}
	restored := restoreTerms(prot, tokens)
	if restored != orig {
		t.Fatalf("expected exact restoration %q, got %q", orig, restored)
	}
}

func TestLLMTranslatorProtocolAndCache(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		var body struct {
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		userMsg := ""
		if len(body.Messages) > 1 {
			userMsg = body.Messages[1].Content
		}
		var reply string
		if strings.Contains(userMsg, "原搜索词") {
			reply = "```json\n{\"en\":\"Elden Ring crack\",\"ja\":\"エルデンリング\"}\n```"
		} else {
			reply = "```json\n[{\"i\":0,\"t\":\"艾尔登法环 v1.16 [FitGirl Repack]\",\"s\":\"包含全部DLC的无损压制版\"}]\n```"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"content": reply}},
			},
		})
	}))
	defer srv.Close()

	cfg := TranslatorConfig{
		Mode:    "llm",
		BaseURL: srv.URL + "/v1",
		APIKey:  "sk-test-key",
		Model:   "test-model-cache",
	}

	ctx := context.Background()
	q1 := TranslateQuery(ctx, srv.Client(), cfg, "老头环 破解", []string{"en", "ja"})
	if q1["en"] != "Elden Ring crack" || q1["ja"] != "エルデンリング" {
		t.Fatalf("unexpected query translation: %+v", q1)
	}
	// Second call must hit cache (0 extra HTTP calls)
	q2 := TranslateQuery(ctx, srv.Client(), cfg, "老头环 破解", []string{"en", "ja"})
	if q2["en"] != "Elden Ring crack" || hits.Load() != 1 {
		t.Fatalf("expected cache hit (hits=1), got hits=%d q2=%+v", hits.Load(), q2)
	}

	cards := []FoldedCard{
		{ID: "c1", Title: "Elden Ring v1.16 [FitGirl Repack]", Snippet: "Includes all DLCs"},
		{ID: "c2", Title: "艾尔登法环 黄金树幽影 简体中文版", Snippet: "已经是中文，不应消耗翻译"},
	}
	out := TranslateCards(ctx, srv.Client(), cfg, cards)
	if out[0].TitleZh != "艾尔登法环 v1.16 [FitGirl Repack]" || out[0].TranslatedBy != "ai" {
		t.Fatalf("unexpected card[0] translation: %+v", out[0])
	}
	if out[1].TitleZh != "" {
		t.Fatalf("expected Chinese card[1] to skip translation, got %+v", out[1])
	}
	if hits.Load() != 2 {
		t.Fatalf("expected exactly 2 HTTP calls total, got %d", hits.Load())
	}
}

func TestMultiLangAltKeywordRelevance(t *testing.T) {
	filter := NewFilterConfig(AdultOff, nil, nil)
	agg := NewFoldingAggregatorWithOptions(filter, AggregatorOptions{
		Keyword:     "老头环",
		AltKeywords: []string{"Elden Ring", "エルデンリング"},
		StrictMatch: true,
		SortBy:      "relevance",
	})
	cards := agg.Ingest([]RawItem{
		{
			Title:   "Elden Ring Shadow of the Erdtree v1.16 [FitGirl Repack]",
			Snippet: "PC Game direct download",
			Channel: "LRepacks",
			Kind:    "post",
		},
		{
			Title:   "Random Cooking Recipe Video",
			Snippet: "Completely unrelated post",
			Channel: "LRepacks",
			Kind:    "post",
		},
	})
	if len(cards) != 1 || !strings.Contains(cards[0].Title, "Elden Ring") {
		t.Fatalf("expected English Elden Ring card to pass strict alt-keyword filter, got %+v", cards)
	}
	if cards[0].Lang != "en" {
		t.Fatalf("expected detected lang=en, got %q", cards[0].Lang)
	}
}
