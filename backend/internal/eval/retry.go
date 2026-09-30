package eval

import (
	"context"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

// providerAttempts is the number of tries for one embed, generate, or judge call.
// Free-tier limits often reject a burst and then accept the same call a few seconds later.
const providerAttempts = 4

// providerRetryWait is the pause before tries 2, 3, and 4.
var providerRetryWait = []time.Duration{5 * time.Second, 15 * time.Second, 45 * time.Second}

// retryProvider runs fn again when the provider error is timeout, rate limit, or unavailable.
// The last error is returned unchanged so the case report still classifies it.
func retryProvider[T any](ctx context.Context, fn func() (T, error)) (T, error) {
	return providers.Retry(ctx, providerAttempts, providerRetryWait, fn)
}
