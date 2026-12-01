package providers

import (
	"context"
	"errors"
	"time"
)

type Kind uint8

const (
	KindUnknown Kind = iota
	KindTimeout
	KindCanceled
	KindRateLimit
	KindAuth
	KindInvalidRequest
	KindUnavailable
	KindNotFound
)

// KindCancelled is a historical alias for KindCanceled.
const KindCancelled = KindCanceled

type Error struct {
	Kind       Kind
	Msg        string
	Err        error
	RetryAfter time.Duration // set from Retry-After on 429; zero means unknown
}

func (e *Error) Error() string {
	if e.Msg != "" {
		return e.Msg
	}
	if e.Err != nil {
		return e.Err.Error()
	}

	return "provider error"
}

func (e *Error) Unwrap() error {
	return e.Err
}

func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && e.Kind == t.Kind
}

func Retryable(err error) bool {
	switch KindOf(err) {
	case KindTimeout, KindRateLimit, KindUnavailable:
		return true
	default:
		return false
	}
}

// RetryAfterOf returns the suggested wait from a rate-limit error, or 0.
func RetryAfterOf(err error) time.Duration {
	var providerErr *Error
	if errors.As(err, &providerErr) {
		return providerErr.RetryAfter
	}
	return 0
}

func KindOf(err error) Kind {
	if err == nil {
		return KindUnknown
	}

	var providerErr *Error
	if errors.As(err, &providerErr) {
		return providerErr.Kind
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return KindTimeout
	}
	if errors.Is(err, context.Canceled) {
		return KindCancelled
	}

	return KindUnknown
}

func NewError(kind Kind, msg string) *Error {
	return &Error{
		Kind: kind,
		Msg:  msg,
	}
}

func Wrap(kind Kind, msg string, err error) *Error {
	if err == nil {
		return nil
	}

	return &Error{
		Kind: kind,
		Msg:  msg,
		Err:  err,
	}
}

func Timeout(err error) error {
	return Wrap(KindTimeout, "provider request timed out", err)
}

func Canceled(err error) error {
	return Wrap(KindCanceled, "provider request canceled", err)
}

func RateLimit(err error) error {
	return Wrap(KindRateLimit, "provider rate limit exceeded", err)
}

func Auth(err error) error {
	return Wrap(KindAuth, "provider authentication failed", err)
}

func InvalidRequest(err error) error {
	return Wrap(KindInvalidRequest, "invalid provider request", err)
}

func Unavailable(err error) error {
	return Wrap(KindUnavailable, "provider unavailable", err)
}

func NotFound(err error) error {
	return Wrap(KindNotFound, "provider resource not found", err)
}
