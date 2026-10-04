package observability

import (
	"log/slog"
	"regexp"
	"strings"
)

const redacted = "[redacted]"

var (
	bearerRE = regexp.MustCompile(`(?i)Bearer\s+\S+`)
	secretRE = regexp.MustCompile(`(?i)\bsk-[A-Za-z0-9_-]{8,}\b`)
)

// Checks if the attribute name represents sensitive information
func sensitiveKey(key string) bool {
	key = strings.ToLower(strings.TrimSpace(key))
	key = strings.NewReplacer(
		"-", "_",
		".", "_",
	).Replace(key)

	switch key {
	case
		"password",
		"secret",
		"api_key",
		"apikey",
		"access_token",
		"refresh_token",
		"id_token",
		"session_secret",
		"client_secret",
		"private_key",
		"authorization",
		"proxy_authorization",
		"cookie",
		"set_cookie",
		"credential",
		"credentials",

		"prompt",
		"question",
		"answer",
		"content",
		"body",
		"raw_content",
		"document_text",
		"provider_body",
		"exception_message",
		"exception_stacktrace",

		"http_url",
		"url_full",
		"url_query":
		return true
	}

	return false
}

// Handles sensitive information inside strings
func scrubString(s string) string {
	lower := strings.ToLower(s)

	if strings.Contains(lower, "postgres://") ||
		strings.Contains(lower, "postgresql://") {
		return redacted
	}

	s = bearerRE.ReplaceAllString(s, "Bearer "+redacted)
	s = secretRE.ReplaceAllString(s, redacted)

	return s
}

// Returns a new attribute with the sensitive information redacted
func scrubAttr(a slog.Attr) slog.Attr {
	a.Value = a.Value.Resolve()

	if sensitiveKey(a.Key) {
		return slog.String(a.Key, redacted)
	}

	switch a.Value.Kind() {
	case slog.KindString:
		return slog.String(
			a.Key,
			scrubString(a.Value.String()),
		)

	case slog.KindGroup:
		group := a.Value.Group()
		cleaned := make([]any, len(group))
		for i, attr := range group {
			cleaned[i] = scrubAttr(attr)
		}
		return slog.Group(a.Key, cleaned...)

	case slog.KindAny:
		return scrubAny(a.Key, a.Value.Any())

	default:
		return a
	}
}

func scrubAny(key string, value any) slog.Attr {
	switch v := value.(type) {
	case nil:
		return slog.Any(key, nil)

	case error:
		return slog.String(key, scrubString(v.Error()))

	case map[string]any:
		return slog.Any(key, scrubMap(v))

	case []any:
		cleaned := make([]any, len(v))

		for i, item := range v {
			cleaned[i] = scrubValue(item)
		}

		return slog.Any(key, cleaned)

	default:
		// Don't stringify arbitrary structs.
		return slog.Any(key, value)
	}
}

func scrubValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		return scrubMap(v)

	case []any:
		out := make([]any, len(v))

		for i, item := range v {
			out[i] = scrubValue(item)
		}

		return out

	case string:
		return scrubString(v)

	case error:
		return scrubString(v.Error())

	default:
		return v
	}
}

func scrubMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))

	for key, value := range in {
		if sensitiveKey(key) {
			out[key] = redacted
			continue
		}

		out[key] = scrubValue(value)
	}

	return out
}
