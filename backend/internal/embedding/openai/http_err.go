package openai

import (
	"context"
	"errors"
	"net"
	"os"

	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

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
