package miaosou

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/proxy"
)

const (
	DefaultTGBaseURL = "https://t.me"
	DefaultUserAgent = "Mozilla/5.0 (Linux; Android 14; Pixel 8 Pro) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36"
)

var (
	runtimeMu  sync.RWMutex
	runtimeCfg = RuntimeConfig{
		ProxyURL: firstNonEmpty(os.Getenv("MIAOSOU_PROXY"), os.Getenv("PROXY"), os.Getenv("HTTPS_PROXY"), os.Getenv("HTTP_PROXY")),
		TGMirror: strings.TrimRight(os.Getenv("MIAOSOU_TG_MIRROR"), "/"),
	}
)

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

// GetRuntimeConfig returns a copy of the current runtime network settings.
func GetRuntimeConfig() RuntimeConfig {
	runtimeMu.RLock()
	defer runtimeMu.RUnlock()
	return runtimeCfg
}

// SetRuntimeConfig hot-reloads proxy and t.me mirror settings without restarting the engine.
func SetRuntimeConfig(cfg RuntimeConfig) RuntimeConfig {
	runtimeMu.Lock()
	defer runtimeMu.Unlock()
	runtimeCfg.ProxyURL = strings.TrimSpace(cfg.ProxyURL)
	runtimeCfg.TGMirror = strings.TrimRight(strings.TrimSpace(cfg.TGMirror), "/")
	return runtimeCfg
}

// ResolveTGBaseURL returns the active Telegram base URL (custom mirror if provided, else https://t.me).
func ResolveTGBaseURL(override string) string {
	if s := strings.TrimRight(strings.TrimSpace(override), "/"); s != "" {
		if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
			s = "https://" + s
		}
		return s
	}
	cfg := GetRuntimeConfig()
	if cfg.TGMirror != "" {
		s := cfg.TGMirror
		if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
			s = "https://" + s
		}
		return s
	}
	return DefaultTGBaseURL
}

// BuildHTTPClient creates an HTTP client honoring either a per-request proxy override,
// the runtime proxy setting, or the OS/environment proxy.
func BuildHTTPClient(proxyOverride string, timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = 12 * time.Second
	}
	proxyStr := strings.TrimSpace(proxyOverride)
	if proxyStr == "" {
		proxyStr = GetRuntimeConfig().ProxyURL
	}

	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   8 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:          64,
		MaxIdleConnsPerHost:   16,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   8 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		Proxy:                 http.ProxyFromEnvironment,
	}

	if proxyStr != "" {
		if parsed, err := url.Parse(proxyStr); err == nil {
			switch strings.ToLower(parsed.Scheme) {
			case "socks5", "socks5h":
				var auth *proxy.Auth
				if parsed.User != nil {
					pwd, _ := parsed.User.Password()
					auth = &proxy.Auth{User: parsed.User.Username(), Password: pwd}
				}
				if dialer, err := proxy.SOCKS5("tcp", parsed.Host, auth, &net.Dialer{Timeout: 8 * time.Second}); err == nil {
					transport.Proxy = nil
					transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
						return dialer.Dial(network, addr)
					}
				}
			case "http", "https":
				transport.Proxy = http.ProxyURL(parsed)
			}
		}
	}

	return &http.Client{
		Transport: transport,
		Timeout:   timeout,
	}
}
