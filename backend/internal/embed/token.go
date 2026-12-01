package embed

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
)

// NewRawToken returns a public raw token and its SHA-256 hex hash.
func NewRawToken() (raw, hash, prefix string, err error) {
	var b [24]byte
	if _, err = rand.Read(b[:]); err != nil {
		return "", "", "", fmt.Errorf("generate embed token: %w", err)
	}
	raw = TokenPrefix + hex.EncodeToString(b[:])
	sum := sha256.Sum256([]byte(raw))
	hash = hex.EncodeToString(sum[:])
	prefix = raw
	if len(prefix) > 12 {
		prefix = prefix[:12]
	}
	return raw, hash, prefix, nil
}

// HashRawToken hashes a presented raw token the same way Create does.
func HashRawToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// NormalizeOrigin returns scheme://host[:port] or an error.
func NormalizeOrigin(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("empty origin")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("parse origin: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("origin scheme must be http or https")
	}
	if u.Host == "" {
		return "", fmt.Errorf("origin host required")
	}
	return u.Scheme + "://" + u.Host, nil
}

// NormalizeOrigins validates and dedupes a list of origins.
func NormalizeOrigins(in []string) ([]string, error) {
	if len(in) == 0 {
		return nil, fmt.Errorf("at least one allowed origin is required")
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, raw := range in {
		norm, err := NormalizeOrigin(raw)
		if err != nil {
			return nil, err
		}
		if _, ok := seen[norm]; ok {
			continue
		}
		seen[norm] = struct{}{}
		out = append(out, norm)
	}
	return out, nil
}

// OriginAllowed reports whether candidate is in the allowlist.
func OriginAllowed(allowed []string, candidate string) bool {
	norm, err := NormalizeOrigin(candidate)
	if err != nil {
		return false
	}
	for _, a := range allowed {
		if a == norm {
			return true
		}
	}
	return false
}
