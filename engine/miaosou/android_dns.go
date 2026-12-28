package miaosou

import (
	"context"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

// InitAndroidDNS configures both TLS system CA paths (SSL_CERT_DIR) and
// net.DefaultResolver when running as a static Go binary inside an Android app
// sandbox where neither /etc/ssl/certs/ca-certificates.crt nor /etc/resolv.conf exists.
func InitAndroidDNS() {
	initAndroidCACerts()

	_, err := os.Stat("/etc/resolv.conf")
	envDNS := strings.TrimSpace(os.Getenv("MIAOSOU_DNS"))
	if err == nil && envDNS == "" {
		return
	}

	var servers []string
	if envDNS != "" {
		for _, item := range strings.Split(envDNS, ",") {
			addr := normalizeDNSAddr(item)
			if addr != "" && !containsStr(servers, addr) {
				servers = append(servers, addr)
			}
		}
	}
	// Reliable multi-region fallbacks (domestic + global)
	for _, fb := range []string{"223.5.5.5:53", "119.29.29.29:53", "8.8.8.8:53", "1.1.1.1:53"} {
		if !containsStr(servers, fb) {
			servers = append(servers, fb)
		}
	}

	dialer := &net.Dialer{Timeout: 3 * time.Second}
	net.DefaultResolver = &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var lastErr error
			for _, srv := range servers {
				conn, err := dialer.DialContext(ctx, network, srv)
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			if lastErr == nil {
				lastErr = fmt.Errorf("no DNS server available")
			}
			return nil, lastErr
		},
	}
	fmt.Printf("[MiaoSou] Android DNS resolver active: %s\n", strings.Join(servers, ", "))
}

func initAndroidCACerts() {
	if os.Getenv("SSL_CERT_FILE") != "" || os.Getenv("SSL_CERT_DIR") != "" {
		return
	}
	if _, err := os.Stat("/etc/ssl/certs/ca-certificates.crt"); err == nil {
		return
	}
	candidates := []string{
		"/apex/com.android.conscrypt/cacerts",
		"/system/etc/security/cacerts",
	}
	var existing []string
	for _, dir := range candidates {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			existing = append(existing, dir)
		}
	}
	if len(existing) > 0 {
		joined := strings.Join(existing, ":")
		_ = os.Setenv("SSL_CERT_DIR", joined)
		fmt.Printf("[MiaoSou] Android CA cert dirs active: %s\n", joined)
	}
}

func normalizeDNSAddr(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	// Strip IPv6 zone if present
	if idx := strings.IndexByte(s, '%'); idx >= 0 {
		s = s[:idx]
	}
	if _, _, err := net.SplitHostPort(s); err == nil {
		return s
	}
	ip := net.ParseIP(s)
	if ip == nil {
		return ""
	}
	return net.JoinHostPort(ip.String(), "53")
}
