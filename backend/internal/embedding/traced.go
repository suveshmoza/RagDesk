package embedding

import (
	"context"
	"time"

	"github.com/suveshmoza/ragdesk/backend/internal/observability"
)

// Traced records spans and metrics around a real embedding client.
func Traced(inner Client) Client {
	if inner == nil {
		return nil
	}
	return tracedClient{inner: inner}
}

type tracedClient struct {
	inner Client
}

func (t tracedClient) ModelInfo() ModelInfo { return t.inner.ModelInfo() }

func (t tracedClient) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	info := t.inner.ModelInfo()
	ctx, span := observability.Start(ctx, "embedding.embed",
		observability.AttrProvider.String(info.Provider),
		observability.AttrModel.String(info.Model),
		observability.AttrBatchSize.Int(len(texts)),
	)
	start := time.Now()
	out, err := t.inner.Embed(ctx, texts)
	observability.DefaultMetrics.ObserveProvider("embedding", info.Provider, "embed", time.Since(start), err)
	observability.End(span, err)
	return out, err
}
