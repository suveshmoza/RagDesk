package embedding

import (
	"context"

	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

// WithRetry wraps Embed with providers.RetryPolicy. Honour Retry-After on 429.
func WithRetry(inner Client, policy providers.RetryPolicy) Client {
	if inner == nil {
		return nil
	}
	return retryClient{inner: inner, policy: policy}
}

type retryClient struct {
	inner  Client
	policy providers.RetryPolicy
}

func (c retryClient) ModelInfo() ModelInfo { return c.inner.ModelInfo() }

func (c retryClient) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	var out [][]float32
	err := c.policy.Do(ctx, func(ctx context.Context) error {
		var callErr error
		out, callErr = c.inner.Embed(ctx, texts)
		return callErr
	})
	return out, err
}
