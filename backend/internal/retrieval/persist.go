package retrieval

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
)

// PersistRetrievals writes ranked hits to query_retrievals when queryID is set.
// Nil queryID → no-op (dry retrieve / unit tests without a parent row).
//
// Rules:
//  1. queryID must belong to orgID (EnsureQuery org-scoped).
//  2. Replace is delete-then-insert for all ranked hits (selected and not).
//  3. Ranks are written as 1..n in hit order (unique).
func PersistRetrievals(ctx context.Context, db QueryRetrievalStore, orgID uuid.UUID, queryID *uuid.UUID, hits []ChunkHit) error {
	if queryID == nil {
		return nil
	}
	if db == nil {
		return providers.NewError(providers.KindInvalidRequest, "query store is required")
	}
	if orgID == uuid.Nil {
		return providers.NewError(providers.KindInvalidRequest, "org_id is required")
	}
	if *queryID == uuid.Nil {
		return providers.NewError(providers.KindInvalidRequest, "query_id is required")
	}

	if err := db.EnsureQuery(ctx, orgID, *queryID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return providers.NewError(providers.KindNotFound, "query not found")
		}
		return err
	}

	rows := make([]RetrievalRow, 0, len(hits))
	for i, h := range hits {
		if h.ChunkID == uuid.Nil {
			continue
		}
		rank := int32(i + 1)
		if h.Rank > 0 {
			rank = int32(h.Rank)
		}
		var ordinal *int32
		if h.ChunkIndex > 0 {
			o := int32(h.ChunkIndex)
			ordinal = &o
		}
		rows = append(rows, RetrievalRow{
			ChunkID:       h.ChunkID,
			Rank:          rank,
			VectorScore:   h.VectorScore,
			RerankScore:   h.RerankScore,
			Selected:      h.Selected,
			DocumentID:    h.DocumentID,
			DocumentTitle: h.DocumentTitle,
			ChunkOrdinal:  ordinal,
		})
	}

	return db.ReplaceQueryRetrievals(ctx, *queryID, rows)
}
