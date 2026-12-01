package providers

import (
	"fmt"
	"net/http"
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
