package llm

import (
	"context"
	"iter"

	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

// WithRetry retries Generate only. Stream is never retried after the call starts
// because the client may already have seen tokens.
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

func (c retryClient) Generate(ctx context.Context, req GenerateRequest) (GenerateResult, error) {
	var out GenerateResult
	err := c.policy.Do(ctx, func(ctx context.Context) error {
		var callErr error
		out, callErr = c.inner.Generate(ctx, req)
		return callErr
	})
	return out, err
}

func (c retryClient) Stream(ctx context.Context, req GenerateRequest) iter.Seq2[StreamEvent, error] {
	return c.inner.Stream(ctx, req)
}
