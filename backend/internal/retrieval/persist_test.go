package retrieval

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

type fakeQueryStore struct {
	query      postgres.Query
	getErr     error
	replaced   [][]postgres.InsertQueryRetrievalsParams
	replaceErr error
}

func (f *fakeQueryStore) GetQuery(_ context.Context, orgID, id uuid.UUID) (postgres.Query, error) {
	if f.getErr != nil {
		return postgres.Query{}, f.getErr
	}
	if f.query.ID != id || f.query.OrgID != orgID {
		return postgres.Query{}, store.ErrNotFound
	}
	return f.query, nil
}

func (f *fakeQueryStore) ReplaceQueryRetrievals(_ context.Context, _ uuid.UUID, rows []postgres.InsertQueryRetrievalsParams) error {
	if f.replaceErr != nil {
		return f.replaceErr
	}
	cp := make([]postgres.InsertQueryRetrievalsParams, len(rows))
	copy(cp, rows)
	f.replaced = append(f.replaced, cp)
	return nil
}

func TestPersistRetrievalsNilQueryID(t *testing.T) {
	f := &fakeQueryStore{}
	err := PersistRetrievals(context.Background(), f, uuid.New(), nil, []ChunkHit{{ChunkID: uuid.New()}})
	if err != nil {
		t.Fatal(err)
	}
	if len(f.replaced) != 0 {
		t.Fatal("expected no DB write when queryID is nil")
	}
}

func TestPersistRetrievalsWritesAllHits(t *testing.T) {
	orgID := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	qid := uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
	c1 := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	c2 := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	score := 0.8
	f := &fakeQueryStore{query: postgres.Query{ID: qid, OrgID: orgID}}

	err := PersistRetrievals(context.Background(), f, orgID, &qid, []ChunkHit{
		{ChunkID: c1, Rank: 1, VectorScore: 0.9, RerankScore: &score, Selected: true},
		{ChunkID: c2, Rank: 2, VectorScore: 0.5, Selected: false},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(f.replaced) != 1 || len(f.replaced[0]) != 2 {
		t.Fatalf("replaced=%v", f.replaced)
	}
	r0, r1 := f.replaced[0][0], f.replaced[0][1]
	if r0.ChunkID.Bytes != c1 || !r0.SelectedForContext || r0.Rank != 1 {
		t.Fatalf("row0=%+v", r0)
	}
	if r1.ChunkID.Bytes != c2 || r1.SelectedForContext || r1.Rank != 2 {
		t.Fatalf("row1=%+v", r1)
	}
	if r0.RerankScore == nil || *r0.RerankScore != score {
		t.Fatalf("rerank=%v", r0.RerankScore)
	}
	if r1.RerankScore != nil {
		t.Fatalf("want nil rerank on row1, got %v", r1.RerankScore)
	}
}

func TestPersistRetrievalsQueryNotFound(t *testing.T) {
	f := &fakeQueryStore{getErr: store.ErrNotFound}
	qid := uuid.New()
	err := PersistRetrievals(context.Background(), f, uuid.New(), &qid, nil)
	if providers.KindOf(err) != providers.KindNotFound {
		t.Fatalf("kind=%v err=%v", providers.KindOf(err), err)
	}
}

func TestPersistRetrievalsWrongOrg(t *testing.T) {
	qid := uuid.New()
	f := &fakeQueryStore{query: postgres.Query{ID: qid, OrgID: uuid.New()}}
	err := PersistRetrievals(context.Background(), f, uuid.New(), &qid, nil)
	if providers.KindOf(err) != providers.KindNotFound {
		t.Fatalf("kind=%v err=%v", providers.KindOf(err), err)
	}
}

func TestPersistRetrievalsIdempotentReplace(t *testing.T) {
	orgID := uuid.New()
	qid := uuid.New()
	c1 := uuid.New()
	c2 := uuid.New()
	f := &fakeQueryStore{query: postgres.Query{ID: qid, OrgID: orgID}}

	_ = PersistRetrievals(context.Background(), f, orgID, &qid, []ChunkHit{
		{ChunkID: c1, Rank: 1, VectorScore: 0.9, Selected: true},
		{ChunkID: c2, Rank: 2, VectorScore: 0.4, Selected: false},
	})
	_ = PersistRetrievals(context.Background(), f, orgID, &qid, []ChunkHit{
		{ChunkID: c2, Rank: 1, VectorScore: 0.95, Selected: true},
	})
	if len(f.replaced) != 2 {
		t.Fatalf("want 2 replaces, got %d", len(f.replaced))
	}
	if len(f.replaced[1]) != 1 || f.replaced[1][0].ChunkID.Bytes != c2 {
		t.Fatalf("second set=%v", f.replaced[1])
	}
}
