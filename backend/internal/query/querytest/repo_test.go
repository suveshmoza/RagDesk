package querytest_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/query"
	"github.com/suveshmoza/ragdesk/backend/internal/query/querytest"
)

func TestFakeRepositoryContract(t *testing.T) {
	querytest.Contract(t, func(t *testing.T) (query.Repository, querytest.Fixture, querytest.GetQuery) {
		t.Helper()
		repo := querytest.NewRepository()
		fx := querytest.Fixture{OrgID: uuid.New(), UserID: uuid.New()}
		get := func(_ context.Context, orgID, id uuid.UUID) (query.Query, error) {
			return repo.Get(orgID, id)
		}
		return repo, fx, get
	})
}
