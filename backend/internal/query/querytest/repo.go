package querytest

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/query"
)

// Repository is an in-memory query.Repository for unit tests.
type Repository struct {
	mu      sync.Mutex
	queries map[uuid.UUID]query.Query

	// Err injects per-method failures.
	Err map[string]error
}

// NewRepository returns an empty fake query repository.
func NewRepository() *Repository {
	return &Repository{
		queries: make(map[uuid.UUID]query.Query),
		Err:     make(map[string]error),
	}
}

var _ query.Repository = (*Repository)(nil)

func (r *Repository) Create(_ context.Context, in query.NewQuery) (query.Query, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.Err["Create"]; err != nil {
		return query.Query{}, err
	}
	status := in.Status
	if status == "" {
		status = query.StatusStreaming
	}
	q := query.Query{
		ID:                  uuid.New(),
		OrgID:               in.OrgID,
		UserID:              in.UserID,
		EmbedTokenID:        in.EmbedTokenID,
		Origin:              in.Origin,
		Question:            in.Question,
		Status:              status,
		LLMProvider:         in.LLMProvider,
		LLMModel:            in.LLMModel,
		PromptVersion:       in.PromptVersion,
		QuestionFingerprint: in.QuestionFingerprint,
		CreatedAt:           time.Now().UTC(),
	}
	r.queries[q.ID] = q
	return q, nil
}

func (r *Repository) Finish(_ context.Context, orgID, id uuid.UUID, finish query.Finish) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.Err["Finish"]; err != nil {
		return err
	}
	q, ok := r.queries[id]
	if !ok || q.OrgID != orgID {
		return query.ErrQueryNotFound
	}
	q.Status = finish.Status
	q.Answer = finish.Answer
	q.PromptTokens = finish.PromptTokens
	q.CompletionTokens = finish.CompletionTokens
	q.Latency = finish.Latency
	q.AnswerabilityScore = finish.AnswerabilityScore
	q.ErrorCode = finish.ErrorCode
	q.Abstained = finish.Abstained
	r.queries[id] = q
	return nil
}

// Get returns a stored query (test helper; not on query.Repository).
func (r *Repository) Get(orgID, id uuid.UUID) (query.Query, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	q, ok := r.queries[id]
	if !ok || q.OrgID != orgID {
		return query.Query{}, query.ErrQueryNotFound
	}
	return q, nil
}
