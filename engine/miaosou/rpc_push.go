package miaosou

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"
)

// RPCPushRequest pushes a magnet/torrent/direct URL to user's remote Aria2 or qBittorrent server.
type RPCPushRequest struct {
	ClientType string `json:"client_type"` // "aria2" | "qbittorrent"
	Endpoint   string `json:"endpoint"`    // e.g. "http://192.168.1.10:6800/jsonrpc" or "http://192.168.1.10:8080"
	Secret     string `json:"secret,omitempty"`
	Username   string `json:"username,omitempty"`
	Password   string `json:"password,omitempty"`
	URL        string `json:"url"`
	Title      string `json:"title,omitempty"`
}

// PushToDownloader dispatches a download URL to Aria2 JSON-RPC or qBittorrent WebUI API.
func PushToDownloader(ctx context.Context, req RPCPushRequest) (string, error) {
	targetURL := strings.TrimSpace(req.URL)
	endpoint := strings.TrimSpace(req.Endpoint)
	if targetURL == "" {
		return "", fmt.Errorf("下载链接不能为空")
	}
	if endpoint == "" {
		return "", fmt.Errorf("请先在设置页填写 Aria2 或 qBittorrent 地址")
	}
	switch strings.ToLower(strings.TrimSpace(req.ClientType)) {
	case "qbittorrent", "qb":
		return pushToQBittorrent(ctx, endpoint, req.Username, req.Password, targetURL)
	default:
		return pushToAria2(ctx, endpoint, req.Secret, targetURL)
	}
}

func pushToAria2(ctx context.Context, endpoint, secret, targetURL string) (string, error) {
	if !strings.Contains(endpoint, "/jsonrpc") {
		endpoint = strings.TrimRight(endpoint, "/") + "/jsonrpc"
	}
	params := []any{}
	if s := strings.TrimSpace(secret); s != "" {
		params = append(params, "token:"+s)
	}
	params = append(params, []string{targetURL})

	payload, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      "miaosou",
		"method":  "aria2.addUri",
		"params":  params,
	})
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	client := &http.Client{Timeout: 10 * time.Second}
	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("Aria2 连接失败: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Aria2 返回 HTTP %d: %s", resp.StatusCode, truncateRunes(string(raw), 120))
	}
	var parsed struct {
		Result string `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", err
	}
	if parsed.Error != nil {
		return "", fmt.Errorf("Aria2 错误: %s", parsed.Error.Message)
	}
	return "已推送至 Aria2 (GID: " + parsed.Result + ")", nil
}

func pushToQBittorrent(ctx context.Context, endpoint, username, password, targetURL string) (string, error) {
	base := strings.TrimRight(endpoint, "/")
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Timeout: 10 * time.Second, Jar: jar}

	reqCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	// Authenticate if username/password provided
	if strings.TrimSpace(username) != "" || strings.TrimSpace(password) != "" {
		form := url.Values{}
		form.Set("username", username)
		form.Set("password", password)
		loginReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, base+"/api/v2/auth/login", strings.NewReader(form.Encode()))
		if err != nil {
			return "", err
		}
		loginReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		loginReq.Header.Set("Referer", base)
		resp, err := client.Do(loginReq)
		if err != nil {
			return "", fmt.Errorf("qBittorrent 登录失败: %w", err)
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 32<<10))
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK || strings.Contains(strings.ToLower(string(body)), "fails") {
			return "", fmt.Errorf("qBittorrent 认证失败 (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
		}
	}

	form := url.Values{}
	form.Set("urls", targetURL)
	addReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, base+"/api/v2/torrents/add", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	addReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	addReq.Header.Set("Referer", base)
	resp, err := client.Do(addReq)
	if err != nil {
		return "", fmt.Errorf("qBittorrent 推送失败: %w", err)
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 32<<10))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("qBittorrent 返回 HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return "已推送至 qBittorrent 离线下载", nil
}
