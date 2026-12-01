package queryrepo

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/suveshmoza/ragdesk/backend/internal/query"
	"github.com/suveshmoza/ragdesk/backend/internal/store/pgconv"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres/sqlc"
)

type QueryRepository struct {
	queries *sqlc.Queries
}

func NewQueryRepository(queries *sqlc.Queries) *QueryRepository {
	return &QueryRepository{queries: queries}
}

var _ query.Repository = (*QueryRepository)(nil)

func (r *QueryRepository) Create(ctx context.Context, q query.NewQuery) (query.Query, error) {
	row, err := r.queries.CreateQuery(ctx, sqlc.CreateQueryParams{
		OrgID:               q.OrgID,
		UserID:              pgconv.AsUUIDPtr(q.UserID),
		EmbedTokenID:        pgconv.AsUUIDPtr(q.EmbedTokenID),
		Origin:              q.Origin,
		Question:            q.Question,
		Status:              string(q.Status),
		LlmProvider:         q.LLMProvider,
		LlmModel:            q.LLMModel,
		PromptVersion:       q.PromptVersion,
		QuestionFingerprint: q.QuestionFingerprint,
	})
	if err != nil {
		return query.Query{}, mapErr(err)
	}
	return toQuery(row), nil
}

func (r *QueryRepository) Finish(ctx context.Context, orgID, id uuid.UUID, finish query.Finish) error {
	var answer *string
	if finish.Answer != "" {
		answer = &finish.Answer
	}
	var errCode *string
	if finish.ErrorCode != "" {
		errCode = &finish.ErrorCode
	}
	latency := int32(finish.Latency.Milliseconds())
	n, err := r.queries.FinishQuery(ctx, sqlc.FinishQueryParams{
		OrgID:              orgID,
		ID:                 id,
		Status:             string(finish.Status),
		Answer:             answer,
		PromptTokens:       int32(finish.PromptTokens),
		CompletionTokens:   int32(finish.CompletionTokens),
		LatencyMs:          &latency,
		AnswerabilityScore: finish.AnswerabilityScore,
		ErrorCode:          errCode,
		Abstained:          finish.Abstained,
	})
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return query.ErrQueryNotFound
	}
	return nil
}

func toQuery(row sqlc.Query) query.Query {
	answer := ""
	if row.Answer != nil {
		answer = *row.Answer
	}
	errCode := ""
	if row.ErrorCode != nil {
		errCode = *row.ErrorCode
	}
	var latency time.Duration
	if row.LatencyMs != nil {
		latency = time.Duration(*row.LatencyMs) * time.Millisecond
	}
	return query.Query{
		ID:                  row.ID,
		OrgID:               row.OrgID,
		UserID:              pgconv.UUIDPtr(row.UserID),
		EmbedTokenID:        pgconv.UUIDPtr(row.EmbedTokenID),
		Origin:              row.Origin,
		Question:            row.Question,
		Answer:              answer,
		Status:              query.Status(row.Status),
		LLMProvider:         row.LlmProvider,
		LLMModel:            row.LlmModel,
		PromptVersion:       row.PromptVersion,
		PromptTokens:        int(row.PromptTokens),
		CompletionTokens:    int(row.CompletionTokens),
		Latency:             latency,
		AnswerabilityScore:  row.AnswerabilityScore,
		ErrorCode:           errCode,
		CreatedAt:           row.CreatedAt,
		Abstained:           row.Abstained,
		QuestionFingerprint: row.QuestionFingerprint,
	}
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return query.ErrQueryNotFound
	}
	return errors.New("database error")
}
