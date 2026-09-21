package memory

import (
	"context"
	"math"
	"sort"
	"sync"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector"
)

// Store is an in-memory vector.Store with mandatory org filtering.
type Store struct {
	mu      sync.RWMutex
	dim     int
	byID    map[uuid.UUID]vector.Record
	byOrgID map[uuid.UUID]map[uuid.UUID]struct{}
}

func New(dimensions int) (*Store, error) {
	if dimensions <= 0 {
		return nil, providers.NewError(providers.KindInvalidRequest, "dimensions must be > 0")
	}
	return &Store{
		dim:     dimensions,
		byID:    make(map[uuid.UUID]vector.Record),
		byOrgID: make(map[uuid.UUID]map[uuid.UUID]struct{}),
	}, nil
}

func (s *Store) Provider() string { return "memory" }

func (s *Store) Upsert(ctx context.Context, records []vector.Record) error {
	if err := ctx.Err(); err != nil {
		return mapCtx(err)
	}
	for _, rec := range records {
		if err := s.validateRecord(rec); err != nil {
			return err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, rec := range records {
		if old, ok := s.byID[rec.ID]; ok && old.Metadata.OrgID != rec.Metadata.OrgID {
			delete(s.byOrgID[old.Metadata.OrgID], rec.ID)
		}
		s.byID[rec.ID] = rec
		org := rec.Metadata.OrgID
		if s.byOrgID[org] == nil {
			s.byOrgID[org] = make(map[uuid.UUID]struct{})
		}
		s.byOrgID[org][rec.ID] = struct{}{}
	}
	return nil
}

func (s *Store) Query(ctx context.Context, req vector.QueryRequest) ([]vector.QueryHit, error) {
	if err := ctx.Err(); err != nil {
		return nil, mapCtx(err)
	}
	if req.OrgID == uuid.Nil {
		return nil, providers.NewError(providers.KindInvalidRequest, "org_id is required")
	}
	if req.TopK <= 0 {
		return nil, providers.NewError(providers.KindInvalidRequest, "top_k must be > 0")
	}
	if len(req.Vector) != s.dim {
		return nil, providers.NewError(providers.KindInvalidRequest, "query vector dimension mismatch")
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	ids := s.byOrgID[req.OrgID]
	hits := make([]vector.QueryHit, 0, len(ids))
	q := l2normalize(req.Vector)
	for id := range ids {
		rec := s.byID[id]
		score := cosine(q, l2normalize(rec.Vector))
		hits = append(hits, vector.QueryHit{
			ID:       rec.ID,
			Score:    score,
			Metadata: rec.Metadata,
		})
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Score == hits[j].Score {
			return hits[i].ID.String() < hits[j].ID.String()
		}
		return hits[i].Score > hits[j].Score
	})
	if len(hits) > req.TopK {
		hits = hits[:req.TopK]
	}
	return hits, nil
}

func (s *Store) Delete(ctx context.Context, orgID uuid.UUID, vectorIDs []uuid.UUID) error {
	if err := ctx.Err(); err != nil {
		return mapCtx(err)
	}
	if orgID == uuid.Nil {
		return providers.NewError(providers.KindInvalidRequest, "org_id is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range vectorIDs {
		rec, ok := s.byID[id]
		if !ok || rec.Metadata.OrgID != orgID {
			continue
		}
		delete(s.byID, id)
		delete(s.byOrgID[orgID], id)
	}
	return nil
}

func (s *Store) Health(context.Context) error { return nil }

func (s *Store) validateRecord(rec vector.Record) error {
	if rec.ID == uuid.Nil || rec.Metadata.ChunkID == uuid.Nil {
		return providers.NewError(providers.KindInvalidRequest, "chunk id is required")
	}
	if rec.ID != rec.Metadata.ChunkID {
		return providers.NewError(providers.KindInvalidRequest, "record id must equal metadata chunk_id")
	}
	if rec.Metadata.OrgID == uuid.Nil {
		return providers.NewError(providers.KindInvalidRequest, "org_id is required")
	}
	if len(rec.Vector) != s.dim {
		return providers.NewError(providers.KindInvalidRequest, "vector dimension mismatch")
	}
	return nil
}

func cosine(a, b []float32) float32 {
	var sum float64
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		sum += float64(a[i]) * float64(b[i])
	}
	return float32(sum)
}

func l2normalize(v []float32) []float32 {
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	if sum == 0 {
		out := make([]float32, len(v))
		if len(out) > 0 {
			out[0] = 1
		}
		return out
	}
	inv := float32(1 / math.Sqrt(sum))
	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = x * inv
	}
	return out
}

func mapCtx(err error) error {
	if err == context.Canceled {
		return providers.Canceled(err)
	}
	return providers.Timeout(err)
}
