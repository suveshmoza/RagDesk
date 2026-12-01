package providers

import (
	"context"
	"math"
	"math/rand/v2"
	"time"
)

// Retry runs fn again when the error is a timeout, rate limit, or unavailable response.
// attempts includes the first call. waits[i] is the pause after attempt i fails.
// When the error carries RetryAfter, that delay is preferred over waits.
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
		if d := RetryAfterOf(err); d > 0 {
			wait = d
		} else if len(waits) > 0 {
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

// RetryPolicy controls exponential backoff with jitter for provider calls.
type RetryPolicy struct {
	Attempts int
	Base     time.Duration
	Max      time.Duration
	Jitter   float64 // 0–1 fraction of delay
}

// DefaultRetry is a conservative policy for embedding and non-streaming generate.
var DefaultRetry = RetryPolicy{
	Attempts: 3,
	Base:     500 * time.Millisecond,
	Max:      30 * time.Second,
	Jitter:   0.2,
}

// Do runs fn with retries while the error is Retryable. Context cancel stops early.
// When the error carries RetryAfter, that delay is used instead of exponential backoff.
func (p RetryPolicy) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	attempts := p.Attempts
	if attempts <= 0 {
		attempts = 1
	}
	var last error
	for i := 0; i < attempts; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		last = fn(ctx)
		if last == nil || !Retryable(last) || i == attempts-1 {
			return last
		}
		delay := p.delay(i, last)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return last
}

func (p RetryPolicy) delay(attempt int, err error) time.Duration {
	if d := RetryAfterOf(err); d > 0 {
		if p.Max > 0 && d > p.Max {
			return p.Max
		}
		return d
	}
	base := p.Base
	if base <= 0 {
		base = 500 * time.Millisecond
	}
	max := p.Max
	if max <= 0 {
		max = 30 * time.Second
	}
	exp := float64(base) * math.Pow(2, float64(attempt))
	if exp > float64(max) {
		exp = float64(max)
	}
	jitter := p.Jitter
	if jitter < 0 {
		jitter = 0
	}
	if jitter > 1 {
		jitter = 1
	}
	if jitter == 0 {
		return time.Duration(exp)
	}
	delta := exp * jitter
	return time.Duration(exp - delta + rand.Float64()*(2*delta))
}
