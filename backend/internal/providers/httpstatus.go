package providers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// FromHTTPStatus maps an upstream provider HTTP status code to a provider error.
// It returns nil for 2xx. Response bodies are never included in the error.
//
//	400, 413, 422 and other unlisted 4xx → KindInvalidRequest (permanent)
//	401, 403                             → KindAuth (permanent)
//	404                                  → KindNotFound (permanent)
//	408, 5xx and unexpected 1xx/3xx      → KindUnavailable (retryable)
//	429                                  → KindRateLimit (retryable)
func FromHTTPStatus(code int) error {
	if code >= 200 && code < 300 {
		return nil
	}

	cause := fmt.Errorf("http status %d", code)
	switch {
	case code == http.StatusTooManyRequests:
		return RateLimit(cause)
	case code == http.StatusUnauthorized || code == http.StatusForbidden:
		return Auth(cause)
	case code == http.StatusNotFound:
		return NotFound(cause)
	case code == http.StatusRequestTimeout:
		return Unavailable(cause)
	case code >= 400 && code < 500:
		// 400, 413, 422 and any other client error are permanent.
		return InvalidRequest(cause)
	default:
		return Unavailable(cause)
	}
}

// FromHTTPResponse maps status via FromHTTPStatus and, for 429, attaches Retry-After.
func FromHTTPResponse(res *http.Response) error {
	if res == nil {
		return Unavailable(fmt.Errorf("nil http response"))
	}
	err := FromHTTPStatus(res.StatusCode)
	if err == nil {
		return nil
	}
	if pe, ok := err.(*Error); ok && pe.Kind == KindRateLimit {
		if d, ok := ParseRetryAfter(res.Header.Get("Retry-After")); ok {
			pe.RetryAfter = d
		}
	}
	return err
}

// ParseRetryAfter parses an HTTP Retry-After value (delta-seconds or HTTP-date).
// Returns false when the header is empty or unparseable.
func ParseRetryAfter(raw string) (time.Duration, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	if secs, err := strconv.Atoi(raw); err == nil {
		if secs < 0 {
			return 0, false
		}
		return time.Duration(secs) * time.Second, true
	}
	if t, err := http.ParseTime(raw); err == nil {
		d := time.Until(t)
		if d < 0 {
			return 0, true
		}
		return d, true
	}
	return 0, false
}
