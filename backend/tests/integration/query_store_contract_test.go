//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/database/queryrepo"
	"github.com/suveshmoza/ragdesk/backend/internal/query"
	"github.com/suveshmoza/ragdesk/backend/internal/query/querytest"
)

func TestPostgresQueryRepositoryContract(t *testing.T) {
	s := openStore(t)
	querytest.Contract(t, func(t *testing.T) (query.Repository, querytest.Fixture, querytest.GetQuery) {
		t.Helper()
		org, user := seedOrgAdmin(t, s, "query-contract-"+uuid.NewString()[:8])
		repo := queryrepo.NewQueryRepository(s.Queries())
		get := func(ctx context.Context, orgID, id uuid.UUID) (query.Query, error) {
			row, err := s.GetQuery(ctx, orgID, id)
			if err != nil {
				return query.Query{}, query.ErrQueryNotFound
			}
			answer := ""
			if row.Answer != nil {
				answer = *row.Answer
			}
			return query.Query{
				ID:               row.ID,
				OrgID:            row.OrgID,
				UserID:           row.UserID,
				Origin:           row.Origin,
				Question:         row.Question,
				Answer:           answer,
				Status:           query.Status(row.Status),
				PromptTokens:     int(row.PromptTokens),
				CompletionTokens: int(row.CompletionTokens),
			}, nil
		}
		return repo, querytest.Fixture{OrgID: org.ID, UserID: user.ID}, get
	})
}
