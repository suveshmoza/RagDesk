package vectortest

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/store/vector"
)

// Contract exercises shared vector.Store behavior for a store of the given dimension.
func Contract(t *testing.T, store vector.Store, dim int) {
	t.Helper()
	if dim <= 0 {
		t.Fatal("dim must be > 0")
	}
	if store.Provider() == "" {
		t.Fatal("Provider() empty")
	}
	if err := store.Health(context.Background()); err != nil {
		t.Fatalf("Health: %v", err)
	}

	orgA := uuid.New()
	orgB := uuid.New()
	idA := uuid.New()
	idB := uuid.New()

	vecA := hotVector(dim, 0)
	vecB := hotVector(dim, 1)

	t.Run("upsert_query_same_org", func(t *testing.T) {
		mustUpsert(t, store, record(idA, orgA, vecA))
		hits, err := store.Query(context.Background(), vector.QueryRequest{
			OrgID:  orgA,
			Vector: vecA,
			TopK:   5,
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(hits) == 0 || hits[0].ID != idA || hits[0].Score <= 0 {
			t.Fatalf("hits = %#v", hits)
		}
	})

	t.Run("org_isolation", func(t *testing.T) {
		mustUpsert(t, store, record(idB, orgB, vecB))
		hits, err := store.Query(context.Background(), vector.QueryRequest{
			OrgID:  orgB,
			Vector: vecA,
			TopK:   10,
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, h := range hits {
			if h.ID == idA {
				t.Fatalf("leaked org A vector into org B: %#v", hits)
			}
		}
	})

	t.Run("overwrite", func(t *testing.T) {
		id := uuid.New()
		mustUpsert(t, store, record(id, orgA, hotVector(dim, 2)))
		mustUpsert(t, store, record(id, orgA, hotVector(dim, 3)))
		hits, err := store.Query(context.Background(), vector.QueryRequest{
			OrgID:  orgA,
			Vector: hotVector(dim, 3),
			TopK:   5,
		})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, h := range hits {
			if h.ID == id {
				found = true
				if h.Score < 0.99 {
					t.Fatalf("expected near-perfect score after overwrite, got %v", h.Score)
				}
			}
		}
		if !found {
			t.Fatal("missing overwritten id")
		}
	})

	t.Run("delete", func(t *testing.T) {
		id := uuid.New()
		mustUpsert(t, store, record(id, orgA, hotVector(dim, 4)))
		if err := store.Delete(context.Background(), orgA, []uuid.UUID{id, uuid.New()}); err != nil {
			t.Fatal(err)
		}
		hits, err := store.Query(context.Background(), vector.QueryRequest{
			OrgID:  orgA,
			Vector: hotVector(dim, 4),
			TopK:   10,
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, h := range hits {
			if h.ID == id {
				t.Fatal("deleted id still present")
			}
		}
	})

	t.Run("wrong_dimension", func(t *testing.T) {
		id := uuid.New()
		err := store.Upsert(context.Background(), []vector.Record{{
			ID:     id,
			Vector: make([]float32, dim+1),
			Metadata: vector.Metadata{
				ChunkID: id,
				OrgID:   orgA,
			},
		}})
		if providers.KindOf(err) != providers.KindInvalidRequest {
			t.Fatalf("kind = %v err=%v", providers.KindOf(err), err)
		}
	})

	t.Run("zero_org", func(t *testing.T) {
		_, err := store.Query(context.Background(), vector.QueryRequest{
			OrgID:  uuid.Nil,
			Vector: hotVector(dim, 0),
			TopK:   1,
		})
		if providers.KindOf(err) != providers.KindInvalidRequest {
			t.Fatalf("kind = %v err=%v", providers.KindOf(err), err)
		}
	})

	t.Run("topk_invalid", func(t *testing.T) {
		_, err := store.Query(context.Background(), vector.QueryRequest{
			OrgID:  orgA,
			Vector: hotVector(dim, 0),
			TopK:   0,
		})
		if providers.KindOf(err) != providers.KindInvalidRequest {
			t.Fatalf("kind = %v err=%v", providers.KindOf(err), err)
		}
	})
}

func mustUpsert(t *testing.T, store vector.Store, rec vector.Record) {
	t.Helper()
	if err := store.Upsert(context.Background(), []vector.Record{rec}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
}

func record(id, org uuid.UUID, vec []float32) vector.Record {
	return vector.Record{
		ID:     id,
		Vector: vec,
		Metadata: vector.Metadata{
			ChunkID:        id,
			OrgID:          org,
			DocumentID:     uuid.New(),
			EmbeddingModel: "test",
		},
	}
}

func hotVector(dim, hot int) []float32 {
	v := make([]float32, dim)
	v[hot%dim] = 1
	return v
}
