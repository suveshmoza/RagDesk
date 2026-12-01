package querytest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/query"
)

// Fixture holds org/user IDs required by FK-backed stores.
type Fixture struct {
	OrgID  uuid.UUID
	UserID uuid.UUID
}

// GetQuery is optional: when provided, Contract verifies Finish mutated the row.
type GetQuery func(ctx context.Context, orgID, id uuid.UUID) (query.Query, error)

// Contract exercises shared query.Repository behaviour.
// get may be nil; when set, finish results are checked via get.
func Contract(t *testing.T, newRepo func(t *testing.T) (query.Repository, Fixture, GetQuery)) {
	t.Helper()
	ctx := context.Background()

	t.Run("create_and_finish", func(t *testing.T) {
		repo, fx, get := newRepo(t)
		userID := fx.UserID
		created, err := repo.Create(ctx, query.NewQuery{
			OrgID:               fx.OrgID,
			UserID:              &userID,
			Origin:              query.OriginLive,
			Question:            "What is RagDesk?",
			Status:              query.StatusStreaming,
			LLMProvider:         "ollama",
			LLMModel:            "llama",
			PromptVersion:       "v1",
			QuestionFingerprint: "fp-" + uuid.NewString(),
		})
		if err != nil {
			t.Fatal(err)
		}
		if created.ID == uuid.Nil || created.Status != query.StatusStreaming {
			t.Fatalf("created=%#v", created)
		}
		score := 0.9
		err = repo.Finish(ctx, fx.OrgID, created.ID, query.Finish{
			Status:             query.StatusCompleted,
			Answer:             "A desk for RAG.",
			PromptTokens:       10,
			CompletionTokens:   20,
			Latency:            50 * time.Millisecond,
			AnswerabilityScore: &score,
		})
		if err != nil {
			t.Fatal(err)
		}
		if get != nil {
			got, err := get(ctx, fx.OrgID, created.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != query.StatusCompleted || got.Answer != "A desk for RAG." {
				t.Fatalf("got=%#v", got)
			}
			if got.PromptTokens != 10 || got.CompletionTokens != 20 {
				t.Fatalf("tokens=%d/%d", got.PromptTokens, got.CompletionTokens)
			}
		}
	})

	t.Run("finish_missing", func(t *testing.T) {
		repo, fx, _ := newRepo(t)
		err := repo.Finish(ctx, fx.OrgID, uuid.New(), query.Finish{Status: query.StatusFailed, ErrorCode: query.CodeInternal})
		if !errors.Is(err, query.ErrQueryNotFound) {
			t.Fatalf("want not found, got %v", err)
		}
	})

	t.Run("finish_wrong_org", func(t *testing.T) {
		repo, fx, _ := newRepo(t)
		userID := fx.UserID
		created, err := repo.Create(ctx, query.NewQuery{
			OrgID:               fx.OrgID,
			UserID:              &userID,
			Origin:              query.OriginLive,
			Question:            "q",
			Status:              query.StatusStreaming,
			LLMProvider:         "ollama",
			LLMModel:            "llama",
			PromptVersion:       "v1",
			QuestionFingerprint: "fp-" + uuid.NewString(),
		})
		if err != nil {
			t.Fatal(err)
		}
		err = repo.Finish(ctx, uuid.New(), created.ID, query.Finish{Status: query.StatusCompleted, Answer: "x"})
		if !errors.Is(err, query.ErrQueryNotFound) {
			t.Fatalf("want not found, got %v", err)
		}
	})
}
