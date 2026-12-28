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

	// Pooled shared transports keyed by normalized proxy URL.
	// Reusing transports enables TCP keep-alive, TLS session resumption, and HTTP/2 multiplexing
	// across consecutive searches and pagination instead of cold-handshaking every request.
	transportPoolMu sync.RWMutex
	transportPool   = make(map[string]*http.Transport, 8)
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

func getSharedTransport(proxyStr string) *http.Transport {
	key := strings.TrimSpace(proxyStr)

	transportPoolMu.RLock()
	if tr, ok := transportPool[key]; ok {
		transportPoolMu.RUnlock()
		return tr
	}
	transportPoolMu.RUnlock()

	transportPoolMu.Lock()
	defer transportPoolMu.Unlock()
	if tr, ok := transportPool[key]; ok {
		return tr
	}

	// Bound pool map size in case user cycles many transient proxy strings.
	if len(transportPool) >= 16 {
		for k, old := range transportPool {
			old.CloseIdleConnections()
			delete(transportPool, k)
		}
	}

	dialer := &net.Dialer{
		Timeout:   7 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	transport := &http.Transport{
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          128,
		MaxIdleConnsPerHost:   24,
		MaxConnsPerHost:       32,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   7 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		Proxy:                 http.ProxyFromEnvironment,
	}

	if key != "" {
		if parsed, err := url.Parse(key); err == nil {
			switch strings.ToLower(parsed.Scheme) {
			case "socks5", "socks5h":
				var auth *proxy.Auth
				if parsed.User != nil {
					pwd, _ := parsed.User.Password()
					auth = &proxy.Auth{User: parsed.User.Username(), Password: pwd}
				}
				if socksDialer, err := proxy.SOCKS5("tcp", parsed.Host, auth, dialer); err == nil {
					transport.Proxy = nil
					if ctxDialer, ok := socksDialer.(proxy.ContextDialer); ok {
						transport.DialContext = ctxDialer.DialContext
					} else {
						transport.DialContext = func(_ context.Context, network, addr string) (net.Conn, error) {
							return socksDialer.Dial(network, addr)
						}
					}
				}
			case "http", "https":
				transport.Proxy = http.ProxyURL(parsed)
			}
		}
	}

	transportPool[key] = transport
	return transport
}

// BuildHTTPClient returns a lightweight HTTP client backed by a pooled shared Transport.
func BuildHTTPClient(proxyOverride string, timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = 12 * time.Second
	}
	proxyStr := strings.TrimSpace(proxyOverride)
	if proxyStr == "" {
		proxyStr = GetRuntimeConfig().ProxyURL
	}
	return &http.Client{
		Transport: getSharedTransport(proxyStr),
		Timeout:   timeout,
	}
}
