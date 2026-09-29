package openai

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"

	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

func mapStatus(code int) error {
	switch {
	case code == http.StatusNotFound:
		return providers.Unavailable(fmt.Errorf("model not available"))
	case code == http.StatusTooManyRequests:
		return providers.RateLimit(fmt.Errorf("rate limited"))
	case code == http.StatusUnauthorized || code == http.StatusForbidden:
		return providers.Auth(fmt.Errorf("unauthorized"))
	case code < 200 || code >= 300:
		return providers.Unavailable(fmt.Errorf("openai status %d", code))
	default:
		return nil
	}
}

func mapHTTPErr(err error) error {
	if err == nil {
		return nil
	}
	if errorsIsCanceled(err) {
		return providers.Canceled(err)
	}
	if errorsIsTimeout(err) {
		return providers.Timeout(err)
	}
	return providers.Unavailable(err)
}

func errorsIsCanceled(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, os.ErrClosed)
}

func errorsIsTimeout(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}
