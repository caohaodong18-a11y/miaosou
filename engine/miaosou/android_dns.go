package miaosou

import (
	"context"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

// InitAndroidDNS configures net.DefaultResolver when running as a static Go binary
// inside an Android app sandbox where /etc/resolv.conf does not exist.
// Without this, Go's pure-Go resolver falls back to [::1]:53 and refuses all lookups.
func InitAndroidDNS() {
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
