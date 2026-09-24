package retrieval

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

// ChunkHit is a trusted retrieval candidate hydrated from Postgres.
// Rank / Selected / RerankScore are filled by later steps.
type ChunkHit struct {
	ChunkID         uuid.UUID
	DocumentID      uuid.UUID
	DocumentTitle   string
	HeadingPath     string
	Content         string
	ChunkIndex      int
	ChunkerVersion  string
	DocumentVersion int
	VectorScore     float64
	RerankScore     *float64
	Rank            int
	Selected        bool
}

// DocumentStore is the Postgres surface HydrateTrusted needs.
type DocumentStore interface {
	GetChunksByIDs(ctx context.Context, orgID uuid.UUID, ids []uuid.UUID) ([]postgres.Chunk, error)
	GetDocument(ctx context.Context, orgID, id uuid.UUID) (postgres.Document, error)
}

// HydrateTrusted loads org-scoped chunk/document rows and drops unsafe candidates.
// Postgres content/title/heading win over vector metadata. Empty input → empty output.
func HydrateTrusted(ctx context.Context, db DocumentStore, orgID uuid.UUID, candidates []CandidateHit) ([]ChunkHit, error) {
	if db == nil {
		return nil, providers.NewError(providers.KindInvalidRequest, "document store is required")
	}
	if orgID == uuid.Nil {
		return nil, providers.NewError(providers.KindInvalidRequest, "org_id is required")
	}
	if len(candidates) == 0 {
		return nil, nil
	}

	ids := make([]uuid.UUID, 0, len(candidates))
	seen := make(map[uuid.UUID]struct{}, len(candidates))
	for _, c := range candidates {
		if c.ChunkID == uuid.Nil {
			continue
		}
		if _, ok := seen[c.ChunkID]; ok {
			continue
		}
		seen[c.ChunkID] = struct{}{}
		ids = append(ids, c.ChunkID)
	}
	if len(ids) == 0 {
		return nil, nil
	}

	rows, err := db.GetChunksByIDs(ctx, orgID, ids)
	if err != nil {
		return nil, err
	}
	byChunk := make(map[uuid.UUID]postgres.Chunk, len(rows))
	for _, row := range rows {
		byChunk[row.ID] = row
	}

	docs := make(map[uuid.UUID]postgres.Document)
	out := make([]ChunkHit, 0, len(candidates))
	for _, cand := range candidates {
		chunk, ok := byChunk[cand.ChunkID]
		if !ok {
			continue // missing / other org / deleted
		}
		if chunk.OrgID != orgID {
			continue
		}

		doc, ok := docs[chunk.DocumentID]
		if !ok {
			loaded, err := db.GetDocument(ctx, orgID, chunk.DocumentID)
			if err != nil {
				if errors.Is(err, store.ErrNotFound) {
					continue
				}
				return nil, err
			}
			docs[chunk.DocumentID] = loaded
			doc = loaded
		}
		if doc.Status != "ready" {
			continue
		}
		if cand.DocumentVersion != 0 && cand.DocumentVersion != int(doc.Version) {
			continue // stale vector metadata
		}

		heading := ""
		if chunk.HeadingPath != nil {
			heading = *chunk.HeadingPath
		}
		out = append(out, ChunkHit{
			ChunkID:         chunk.ID,
			DocumentID:      chunk.DocumentID,
			DocumentTitle:   doc.Title,
			HeadingPath:     heading,
			Content:         chunk.Content,
			ChunkIndex:      int(chunk.ChunkIndex),
			ChunkerVersion:  chunk.ChunkerVersion,
			DocumentVersion: int(doc.Version),
			VectorScore:     cand.VectorScore,
		})
	}
	return out, nil
}
