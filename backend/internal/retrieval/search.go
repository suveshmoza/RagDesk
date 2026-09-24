package retrieval

import (
	"context"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector"
)

// CandidateHit is a vector-store match before trusted Postgres hydration (Step D).
type CandidateHit struct {
	ChunkID         uuid.UUID
	DocumentID      uuid.UUID
	OrgID           uuid.UUID
	HeadingPath     string
	DocumentVersion int
	ChunkerVersion  string
	EmbeddingModel  string
	VectorScore     float64
}

// SearchVectors queries the vector store with a mandatory org filter.
// An empty hit list is success (no error). Zero OrgID or invalid topK → InvalidRequest.
func SearchVectors(ctx context.Context, store vector.Store, orgID uuid.UUID, queryVec []float32, topK int) ([]CandidateHit, error) {
	if store == nil {
		return nil, providers.NewError(providers.KindInvalidRequest, "vector store is required")
	}
	if orgID == uuid.Nil {
		return nil, providers.NewError(providers.KindInvalidRequest, "org_id is required")
	}
	if topK <= 0 {
		return nil, providers.NewError(providers.KindInvalidRequest, "top_k must be > 0")
	}
	if len(queryVec) == 0 {
		return nil, providers.NewError(providers.KindInvalidRequest, "query vector is required")
	}

	hits, err := store.Query(ctx, vector.QueryRequest{
		OrgID:  orgID,
		Vector: queryVec,
		TopK:   topK,
	})
	if err != nil {
		return nil, err
	}

	out := make([]CandidateHit, 0, len(hits))
	for _, h := range hits {
		chunkID := h.ID
		if chunkID == uuid.Nil {
			chunkID = h.Metadata.ChunkID
		}
		if chunkID == uuid.Nil {
			continue
		}
		out = append(out, CandidateHit{
			ChunkID:         chunkID,
			DocumentID:      h.Metadata.DocumentID,
			OrgID:           h.Metadata.OrgID,
			HeadingPath:     h.Metadata.HeadingPath,
			DocumentVersion: h.Metadata.DocumentVersion,
			ChunkerVersion:  h.Metadata.ChunkerVersion,
			EmbeddingModel:  h.Metadata.EmbeddingModel,
			VectorScore:     float64(h.Score),
		})
	}
	return out, nil
}
