package observability

import (
	"fmt"
	"log/slog"
	"regexp"
	"strings"
)

const redacted = "[redacted]"

var (
	bearerRE = regexp.MustCompile(`(?i)bearer\s+\S+`)
	skRE     = regexp.MustCompile(`sk-[A-Za-z0-9_-]{8,}`)
)

func sensitiveKey(key string) bool {
	k := strings.ToLower(strings.TrimSpace(key))
	k = strings.ReplaceAll(k, "-", "_")
	k = strings.ReplaceAll(k, ".", "_")
	switch k {
	case "question", "answer", "prompt", "content", "body",
		"authorization", "cookie", "set_cookie",
		"api_key", "apikey", "password", "secret",
		"raw_content", "document_text", "provider_body",
		"access_token", "refresh_token", "session_secret",
		"http_url", "url_full", "url_query",
		"exception_message", "exception_stacktrace":
		return true
	default:
		return false
	}
}

func scrubString(s string) string {
	lower := strings.ToLower(s)
	if strings.Contains(lower, "postgres://") || strings.Contains(lower, "postgresql://") {
		return redacted
	}
	if bearerRE.MatchString(s) || skRE.MatchString(s) {
		return redacted
	}
	return s
}

func scrubAttr(a slog.Attr) slog.Attr {
	a.Value = a.Value.Resolve()
	if sensitiveKey(a.Key) {
		return slog.String(a.Key, redacted)
	}
	switch a.Value.Kind() {
	case slog.KindString:
		return slog.String(a.Key, scrubString(a.Value.String()))
	case slog.KindGroup:
		group := a.Value.Group()
		cleaned := make([]any, 0, len(group))
		for _, g := range group {
			cleaned = append(cleaned, scrubAttr(g))
		}
		return slog.Group(a.Key, cleaned...)
	case slog.KindAny:
		switch v := a.Value.Any().(type) {
		case error:
			if v == nil {
				return a
			}
			return slog.String(a.Key, scrubString(v.Error()))
		case map[string]any:
			return slog.Any(a.Key, scrubMap(v))
		default:
			s := fmt.Sprint(v)
			if scrubString(s) != s {
				return slog.String(a.Key, scrubString(s))
			}
			return a
		}
	default:
		return a
	}
}

func scrubMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		if sensitiveKey(k) {
			out[k] = redacted
			continue
		}
		switch t := v.(type) {
		case string:
			out[k] = scrubString(t)
		case map[string]any:
			out[k] = scrubMap(t)
		case error:
			if t == nil {
				out[k] = t
			} else {
				out[k] = scrubString(t.Error())
			}
		default:
			s := fmt.Sprint(t)
			if scrubString(s) != s {
				out[k] = scrubString(s)
			} else {
				out[k] = v
			}
		}
	}
	return out
}
