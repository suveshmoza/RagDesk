package retrieval

import (
	"context"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

// ChunkRecord is the hydrate view of a chunk row (no sqlc/pgtype).
type ChunkRecord struct {
	ID             uuid.UUID
	OrgID          uuid.UUID
	DocumentID     uuid.UUID
	Content        string
	HeadingPath    string
	ChunkIndex     int
	ChunkerVersion string
}

// DocumentRecord is the hydrate view of a document row.
type DocumentRecord struct {
	ID      uuid.UUID
	OrgID   uuid.UUID
	Title   string
	Status  string
	Version int
}

// RetrievalRow is one query_retrievals write (no pgtype).
type RetrievalRow struct {
	ChunkID      uuid.UUID
	Rank         int32
	VectorScore  float64
	RerankScore  *float64
	Selected     bool
	DocumentID   uuid.UUID
	DocumentTitle string
	ChunkOrdinal *int32
}

// DocumentStore is the Postgres surface HydrateTrusted needs.
type DocumentStore interface {
	GetChunksByIDs(ctx context.Context, orgID uuid.UUID, ids []uuid.UUID) ([]ChunkRecord, error)
	GetDocument(ctx context.Context, orgID, id uuid.UUID) (DocumentRecord, error)
}

// QueryRetrievalStore is the Postgres surface PersistRetrievals needs.
type QueryRetrievalStore interface {
	EnsureQuery(ctx context.Context, orgID, id uuid.UUID) error
	ReplaceQueryRetrievals(ctx context.Context, queryID uuid.UUID, rows []RetrievalRow) error
}

type storeAdapter struct {
	inner *postgres.Store
}

// AdaptStore wraps *postgres.Store as DocumentStore and QueryRetrievalStore.
func AdaptStore(db *postgres.Store) *storeAdapter {
	if db == nil {
		return nil
	}
	return &storeAdapter{inner: db}
}

func (a *storeAdapter) GetChunksByIDs(ctx context.Context, orgID uuid.UUID, ids []uuid.UUID) ([]ChunkRecord, error) {
	rows, err := a.inner.GetChunksByIDs(ctx, orgID, ids)
	if err != nil {
		return nil, err
	}
	out := make([]ChunkRecord, len(rows))
	for i, r := range rows {
		heading := ""
		if r.HeadingPath != nil {
			heading = *r.HeadingPath
		}
		out[i] = ChunkRecord{
			ID:             r.ID,
			OrgID:          r.OrgID,
			DocumentID:     r.DocumentID,
			Content:        r.Content,
			HeadingPath:    heading,
			ChunkIndex:     int(r.ChunkIndex),
			ChunkerVersion: r.ChunkerVersion,
		}
	}
	return out, nil
}

func (a *storeAdapter) GetDocument(ctx context.Context, orgID, id uuid.UUID) (DocumentRecord, error) {
	d, err := a.inner.GetDocument(ctx, orgID, id)
	if err != nil {
		return DocumentRecord{}, err
	}
	return DocumentRecord{
		ID:      d.ID,
		OrgID:   d.OrgID,
		Title:   d.Title,
		Status:  d.Status,
		Version: int(d.Version),
	}, nil
}

func (a *storeAdapter) EnsureQuery(ctx context.Context, orgID, id uuid.UUID) error {
	_, err := a.inner.GetQuery(ctx, orgID, id)
	return err
}

func (a *storeAdapter) ReplaceQueryRetrievals(ctx context.Context, queryID uuid.UUID, rows []RetrievalRow) error {
	params := make([]postgres.InsertQueryRetrievalsParams, len(rows))
	for i, r := range rows {
		title := r.DocumentTitle
		params[i] = postgres.InsertQueryRetrievalsParams{
			QueryID:            queryID,
			ChunkID:            postgres.AsUUID(r.ChunkID),
			Rank:               r.Rank,
			VectorScore:        r.VectorScore,
			RerankScore:        r.RerankScore,
			SelectedForContext: r.Selected,
			DocumentID:         postgres.AsUUID(r.DocumentID),
			DocumentTitle:      &title,
			ChunkOrdinal:       r.ChunkOrdinal,
		}
	}
	return a.inner.ReplaceQueryRetrievals(ctx, queryID, params)
}
