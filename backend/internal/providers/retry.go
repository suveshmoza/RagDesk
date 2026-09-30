package providers

import (
	"context"
	"time"
)

// Retry runs fn again when the error is a timeout, rate limit, or unavailable response.
// attempts includes the first call. waits[i] is the pause after attempt i fails.
// The last error is returned unchanged.
func Retry[T any](ctx context.Context, attempts int, waits []time.Duration, fn func() (T, error)) (T, error) {
	var zero T
	if attempts < 1 {
		attempts = 1
	}
	var err error
	for attempt := 0; attempt < attempts; attempt++ {
		var value T
		value, err = fn()
		if err == nil || !Retryable(err) || attempt == attempts-1 {
			return value, err
		}
		wait := time.Duration(0)
		if len(waits) > 0 {
			wait = waits[len(waits)-1]
			if attempt < len(waits) {
				wait = waits[attempt]
			}
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return zero, ctx.Err()
		case <-timer.C:
		}
	}
	return zero, err
}
