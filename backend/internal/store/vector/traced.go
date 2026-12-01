package vector

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/observability"
)

// Traced records spans and metrics around a real vector store.
func Traced(inner Store) Store {
	if inner == nil {
		return nil
	}
	return tracedStore{inner: inner}
}

type tracedStore struct {
	inner Store
}

func (t tracedStore) Provider() string { return t.inner.Provider() }

func (t tracedStore) Dimensions() int { return t.inner.Dimensions() }

func (t tracedStore) Health(ctx context.Context) error { return t.inner.Health(ctx) }

func (t tracedStore) Upsert(ctx context.Context, records []Record) error {
	ctx, span := observability.Start(ctx, "vector.upsert",
		observability.AttrProvider.String(t.inner.Provider()),
		observability.AttrRecords.Int(len(records)),
	)
	start := time.Now()
	err := t.inner.Upsert(ctx, records)
	observability.DefaultMetrics.ObserveProvider("vector", t.inner.Provider(), "upsert", time.Since(start), err)
	observability.End(span, err)
	return err
}

func (t tracedStore) Query(ctx context.Context, req QueryRequest) ([]QueryHit, error) {
	ctx, span := observability.Start(ctx, "vector.query",
		observability.AttrProvider.String(t.inner.Provider()),
		observability.AttrTopK.Int(req.TopK),
	)
	start := time.Now()
	hits, err := t.inner.Query(ctx, req)
	observability.DefaultMetrics.ObserveProvider("vector", t.inner.Provider(), "query", time.Since(start), err)
	observability.End(span, err)
	return hits, err
}

func (t tracedStore) Delete(ctx context.Context, orgID uuid.UUID, vectorIDs []uuid.UUID) error {
	ctx, span := observability.Start(ctx, "vector.delete",
		observability.AttrProvider.String(t.inner.Provider()),
		observability.AttrRecords.Int(len(vectorIDs)),
	)
	start := time.Now()
	err := t.inner.Delete(ctx, orgID, vectorIDs)
	observability.DefaultMetrics.ObserveProvider("vector", t.inner.Provider(), "delete", time.Since(start), err)
	observability.End(span, err)
	return err
}
