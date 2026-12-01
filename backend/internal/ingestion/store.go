package ingestion

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

// PipelineDB is the persistence surface used by the ingest pipeline and reconciler.
// Concrete *postgres.Store satisfies it via [AdaptStore].
type PipelineDB interface {
	GetDocument(ctx context.Context, orgID, id uuid.UUID) (postgres.Document, error)
	UpdateDocumentStatus(ctx context.Context, orgID, id uuid.UUID, status string, from ...string) error
	DeleteDocument(ctx context.Context, orgID, id uuid.UUID) error
	ListChunksByDocument(ctx context.Context, orgID, documentID uuid.UUID) ([]postgres.Chunk, error)
	MarkChunksIndexedByDocument(ctx context.Context, orgID, documentID uuid.UUID) error
	DeleteChunksByDocument(ctx context.Context, orgID, documentID uuid.UUID) error
	InsertChunks(ctx context.Context, rows []postgres.InsertChunksParams) error
	ListReadyDocumentsMissingChunks(ctx context.Context, limit int32) ([]postgres.Document, error)
	ListStuckDeletingDocuments(ctx context.Context, updatedBefore time.Time, limit int32) ([]postgres.Document, error)
	InTx(ctx context.Context, fn func(PipelineDB) error) error
}

type storeAdapter struct {
	inner *postgres.Store
}

// AdaptStore wraps *postgres.Store as a PipelineDB.
func AdaptStore(db *postgres.Store) PipelineDB {
	if db == nil {
		return nil
	}
	return storeAdapter{inner: db}
}

func (a storeAdapter) GetDocument(ctx context.Context, orgID, id uuid.UUID) (postgres.Document, error) {
	return a.inner.GetDocument(ctx, orgID, id)
}

func (a storeAdapter) UpdateDocumentStatus(ctx context.Context, orgID, id uuid.UUID, status string, from ...string) error {
	return a.inner.UpdateDocumentStatus(ctx, orgID, id, status, from...)
}

func (a storeAdapter) DeleteDocument(ctx context.Context, orgID, id uuid.UUID) error {
	return a.inner.DeleteDocument(ctx, orgID, id)
}

func (a storeAdapter) ListChunksByDocument(ctx context.Context, orgID, documentID uuid.UUID) ([]postgres.Chunk, error) {
	return a.inner.ListChunksByDocument(ctx, orgID, documentID)
}

func (a storeAdapter) MarkChunksIndexedByDocument(ctx context.Context, orgID, documentID uuid.UUID) error {
	return a.inner.MarkChunksIndexedByDocument(ctx, orgID, documentID)
}

func (a storeAdapter) DeleteChunksByDocument(ctx context.Context, orgID, documentID uuid.UUID) error {
	return a.inner.DeleteChunksByDocument(ctx, orgID, documentID)
}

func (a storeAdapter) InsertChunks(ctx context.Context, rows []postgres.InsertChunksParams) error {
	return a.inner.InsertChunks(ctx, rows)
}

func (a storeAdapter) ListReadyDocumentsMissingChunks(ctx context.Context, limit int32) ([]postgres.Document, error) {
	return a.inner.ListReadyDocumentsMissingChunks(ctx, limit)
}

func (a storeAdapter) ListStuckDeletingDocuments(ctx context.Context, updatedBefore time.Time, limit int32) ([]postgres.Document, error) {
	return a.inner.ListStuckDeletingDocuments(ctx, updatedBefore, limit)
}

func (a storeAdapter) InTx(ctx context.Context, fn func(PipelineDB) error) error {
	return a.inner.InTx(ctx, func(tx *postgres.Store) error {
		return fn(AdaptStore(tx))
	})
}
