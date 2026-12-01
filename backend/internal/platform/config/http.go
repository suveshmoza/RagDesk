package config

import (
	"fmt"
	"net"
	"strings"
)

type HTTP struct {
	Addr           string
	MaxUploadBytes int64
	// TrustedProxies are CIDRs whose X-Forwarded-For headers are honoured.
	// Empty means RemoteAddr only (clients cannot spoof rate-limit keys).
	TrustedProxies []string
}

func loadHTTP() HTTP {
	return HTTP{
		Addr:           getenv("HTTP_ADDR", ":8080"),
		MaxUploadBytes: int64(getenvInt("MAX_UPLOAD_BYTES", 2*1024*1024)),
		TrustedProxies: getenvCSV("TRUSTED_PROXIES"),
	}
}

func (h HTTP) Validate() error {
	if strings.TrimSpace(h.Addr) == "" {
		return fmt.Errorf("HTTP_ADDR must not be empty")
	}
	if h.MaxUploadBytes <= 0 {
		return fmt.Errorf("MAX_UPLOAD_BYTES must be positive")
	}
	for _, cidr := range h.TrustedProxies {
		if _, _, err := net.ParseCIDR(cidr); err != nil {
			return fmt.Errorf("TRUSTED_PROXIES: invalid CIDR %q: %w", cidr, err)
		}
	}
	return nil
}
