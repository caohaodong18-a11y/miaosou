package miaosou

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExtractSmartBadges(t *testing.T) {
	b1 := ExtractSmartBadges("Elden Ring v1.16 [FitGirl Repack] Switch NSP", "")
	joined1 := strings.Join(b1, ",")
	if !strings.Contains(joined1, "Switch NSP") || !strings.Contains(joined1, "FitGirl") || !strings.Contains(joined1, "v1.16") {
		t.Fatalf("expected Switch NSP, FitGirl, v1.16 badges, got %v", b1)
	}
	b2 := ExtractSmartBadges("[無修正] FC2-PPV-4512345 4K", "uncensored")
	joined2 := strings.Join(b2, ",")
	if !strings.Contains(joined2, "FC2-PPV-4512345") || !strings.Contains(joined2, "无修正") {
		t.Fatalf("expected FC2 code and 无修正 badge, got %v", b2)
	}
}

func TestPushToAria2RPC(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["method"] != "aria2.addUri" {
			t.Fatalf("unexpected method: %v", body["method"])
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      "miaosou",
			"result":  "2089b05ecca3d829",
		})
	}))
	defer srv.Close()

	msg, err := PushToDownloader(context.Background(), RPCPushRequest{
		ClientType: "aria2",
		Endpoint:   srv.URL,
		Secret:     "mysecret",
		URL:        "magnet:?xt=urn:btih:1234567890abcdef1234567890abcdef12345678",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(msg, "2089b05ecca3d829") {
		t.Fatalf("unexpected message: %s", msg)
	}
}
