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
	GetDocument(ctx context.Context, orgID, id uuid.UUID) (Document, error)
	UpdateDocumentStatus(ctx context.Context, orgID, id uuid.UUID, status string, from ...string) error
	DeleteDocument(ctx context.Context, orgID, id uuid.UUID) error
	ListChunksByDocument(ctx context.Context, orgID, documentID uuid.UUID) ([]ChunkRow, error)
	MarkChunksIndexedByDocument(ctx context.Context, orgID, documentID uuid.UUID) error
	DeleteChunksByDocument(ctx context.Context, orgID, documentID uuid.UUID) error
	InsertChunks(ctx context.Context, rows []NewChunk) error
	ListReadyDocumentsMissingChunks(ctx context.Context, limit int32) ([]Document, error)
	ListStuckDeletingDocuments(ctx context.Context, updatedBefore time.Time, limit int32) ([]Document, error)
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

func toDocument(d postgres.Document) Document {
	return Document{
		ID:         d.ID,
		OrgID:      d.OrgID,
		Title:      d.Title,
		RawContent: d.RawContent,
		Status:     d.Status,
		Version:    int(d.Version),
		UpdatedAt:  d.UpdatedAt,
	}
}

func toChunk(c postgres.Chunk) ChunkRow {
	heading := ""
	if c.HeadingPath != nil {
		heading = *c.HeadingPath
	}
	return ChunkRow{
		ID:                c.ID,
		OrgID:             c.OrgID,
		DocumentID:        c.DocumentID,
		VectorID:          c.VectorID,
		Content:           c.Content,
		ContentHash:       c.ContentHash,
		TokenCount:        int(c.TokenCount),
		HeadingPath:       heading,
		ChunkIndex:        int(c.ChunkIndex),
		ChunkerVersion:    c.ChunkerVersion,
		EmbeddingProvider: c.EmbeddingProvider,
		EmbeddingModel:    c.EmbeddingModel,
	}
}

func (a storeAdapter) GetDocument(ctx context.Context, orgID, id uuid.UUID) (Document, error) {
	d, err := a.inner.GetDocument(ctx, orgID, id)
	if err != nil {
		return Document{}, err
	}
	return toDocument(d), nil
}

func (a storeAdapter) UpdateDocumentStatus(ctx context.Context, orgID, id uuid.UUID, status string, from ...string) error {
	return a.inner.UpdateDocumentStatus(ctx, orgID, id, status, from...)
}

func (a storeAdapter) DeleteDocument(ctx context.Context, orgID, id uuid.UUID) error {
	return a.inner.DeleteDocument(ctx, orgID, id)
}

func (a storeAdapter) ListChunksByDocument(ctx context.Context, orgID, documentID uuid.UUID) ([]ChunkRow, error) {
	rows, err := a.inner.ListChunksByDocument(ctx, orgID, documentID)
	if err != nil {
		return nil, err
	}
	out := make([]ChunkRow, len(rows))
	for i, r := range rows {
		out[i] = toChunk(r)
	}
	return out, nil
}

func (a storeAdapter) MarkChunksIndexedByDocument(ctx context.Context, orgID, documentID uuid.UUID) error {
	return a.inner.MarkChunksIndexedByDocument(ctx, orgID, documentID)
}

func (a storeAdapter) DeleteChunksByDocument(ctx context.Context, orgID, documentID uuid.UUID) error {
	return a.inner.DeleteChunksByDocument(ctx, orgID, documentID)
}

func (a storeAdapter) InsertChunks(ctx context.Context, rows []NewChunk) error {
	params := make([]postgres.InsertChunksParams, len(rows))
	for i, r := range rows {
		var heading *string
		if r.HeadingPath != "" {
			h := r.HeadingPath
			heading = &h
		}
		params[i] = postgres.InsertChunksParams{
			ID:                r.ID,
			OrgID:             r.OrgID,
			DocumentID:        r.DocumentID,
			VectorID:          r.VectorID,
			Content:           r.Content,
			ContentHash:       r.ContentHash,
			TokenCount:        int32(r.TokenCount),
			HeadingPath:       heading,
			ChunkIndex:        int32(r.ChunkIndex),
			ChunkerVersion:    r.ChunkerVersion,
			EmbeddingProvider: r.EmbeddingProvider,
			EmbeddingModel:    r.EmbeddingModel,
		}
	}
	return a.inner.InsertChunks(ctx, params)
}

func (a storeAdapter) ListReadyDocumentsMissingChunks(ctx context.Context, limit int32) ([]Document, error) {
	rows, err := a.inner.ListReadyDocumentsMissingChunks(ctx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]Document, len(rows))
	for i, r := range rows {
		out[i] = toDocument(r)
	}
	return out, nil
}

func (a storeAdapter) ListStuckDeletingDocuments(ctx context.Context, updatedBefore time.Time, limit int32) ([]Document, error) {
	rows, err := a.inner.ListStuckDeletingDocuments(ctx, updatedBefore, limit)
	if err != nil {
		return nil, err
	}
	out := make([]Document, len(rows))
	for i, r := range rows {
		out[i] = toDocument(r)
	}
	return out, nil
}

func (a storeAdapter) InTx(ctx context.Context, fn func(PipelineDB) error) error {
	return a.inner.InTx(ctx, func(tx *postgres.Store) error {
		return fn(AdaptStore(tx))
	})
}
