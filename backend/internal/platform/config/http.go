package config

import (
	"fmt"
	"strings"
)

type HTTP struct {
	Addr           string
	MaxUploadBytes int64
}

func loadHTTP() HTTP {
	return HTTP{
		Addr:           getenv("HTTP_ADDR", ":8080"),
		MaxUploadBytes: int64(getenvInt("MAX_UPLOAD_BYTES", 2*1024*1024)),
	}
}

func (h HTTP) Validate() error {
	if strings.TrimSpace(h.Addr) == "" {
		return fmt.Errorf("HTTP_ADDR must not be empty")
	}
	if h.MaxUploadBytes <= 0 {
		return fmt.Errorf("MAX_UPLOAD_BYTES must be positive")
	}
	return nil
}
