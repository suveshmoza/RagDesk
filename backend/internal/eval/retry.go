package eval

import (
	"context"
	"iter"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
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

// WithRetry wraps a retriever so the shared ask flow gets the same retry policy eval always had.
func WithRetry(r Retriever) Retriever { return retryRetriever{inner: r} }

type retryRetriever struct{ inner Retriever }

func (r retryRetriever) Retrieve(ctx context.Context, req retrieval.Request) (retrieval.Result, error) {
	return retryProvider(ctx, func() (retrieval.Result, error) { return r.inner.Retrieve(ctx, req) })
}

// WithRetryLLM wraps a client for the ask flow. Generate and the call that opens a stream
// are retried. An error that arrives mid-stream is not, because tokens may already be counted.
func WithRetryLLM(c llm.Client) llm.Client { return retryLLM{Client: c} }

type retryLLM struct{ llm.Client }

func (c retryLLM) Generate(ctx context.Context, req llm.GenerateRequest) (llm.GenerateResult, error) {
	return retryProvider(ctx, func() (llm.GenerateResult, error) { return c.Client.Generate(ctx, req) })
}

func (c retryLLM) Stream(ctx context.Context, req llm.GenerateRequest) iter.Seq2[llm.StreamEvent, error] {
	// Do not retry after the stream has started; tokens may already be visible.
	return c.Client.Stream(ctx, req)
}
