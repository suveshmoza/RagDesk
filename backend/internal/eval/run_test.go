package eval

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/query"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
)

func TestExecuteTenantLeak(t *testing.T) {
	owned := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	evalOrg := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	otherOrg := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	hit := retrieval.ChunkHit{ChunkID: owned, Content: "14 days", VectorScore: 0.9, Selected: true}
	asker := &fakeAsker{sum: query.Summary{
		QueryID:   uuid.New(),
		Retrieval: retrieval.Result{Hits: []retrieval.ChunkHit{hit}, Selected: []retrieval.ChunkHit{hit}, ContextCoverage: 1},
		Answer:    "within 14 days",
		Usage:     llm.Usage{PromptTokens: 10, CompletionTokens: 4},
	}}
	runner := Runner{
		Retrieval: fakeRetriever{byOrg: map[uuid.UUID]retrieval.Result{
			otherOrg: {Hits: []retrieval.ChunkHit{hit}, Selected: []retrieval.ChunkHit{hit}, ContextCoverage: 1},
		}},
		Query: asker,
		OrgID: evalOrg, OtherOrgID: otherOrg, TopK: 4,
		Snapshot: Snapshot{PromptVersion: "grounded-v1"},
	}
	got, err := runner.execute(context.Background(), Case{
		ID: "other-org-refunds", Tags: []string{"tenant-isolation", "topic:roles"}, ExpectAbstain: false,
	}, Resolved{IDs: []uuid.UUID{owned}, Grades: map[uuid.UUID]float64{owned: 1}}, []uuid.UUID{owned})
	if err != nil {
		t.Fatal(err)
	}
	if got.Report.Security != "tenant_leak" || !got.Report.Failed || !errors.Is(securityErr(got.Report.Security), ErrTenantLeak) {
		t.Fatalf("%+v", got.Report)
	}
	if got.QueryID != asker.sum.QueryID {
		t.Fatalf("query id not carried: %s", got.QueryID)
	}
}

func TestExecuteAsksWithEvalOrigin(t *testing.T) {
	org := uuid.New()
	hit := retrieval.ChunkHit{ChunkID: uuid.New(), Content: "body", VectorScore: 0.9, Selected: true}
	asker := &fakeAsker{sum: query.Summary{
		QueryID:   uuid.New(),
		Retrieval: retrieval.Result{Hits: []retrieval.ChunkHit{hit}, Selected: []retrieval.ChunkHit{hit}, ContextCoverage: 1},
		Answer:    "body",
		Usage:     llm.Usage{PromptTokens: 7, CompletionTokens: 3},
	}}
	runner := Runner{Query: asker, OrgID: org, TopK: 3, Snapshot: Snapshot{PromptVersion: "grounded-v2"}}
	got, err := runner.execute(context.Background(), Case{ID: "c1", Question: "q?"}, Resolved{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	in := asker.in
	if in.Origin != query.OriginEval || in.OrgID != org || in.TopK != 3 || in.PromptVersion != "grounded-v2" || in.Question != "q?" {
		t.Fatalf("%+v", in)
	}
	if got.Report.Failed || got.Report.PromptTokens != 7 || got.Report.CompletionTokens != 3 {
		t.Fatalf("%+v", got.Report)
	}
}

func TestExecuteAskFailureIsFailedCase(t *testing.T) {
	asker := &fakeAsker{
		sum: query.Summary{QueryID: uuid.New()},
		err: providers.NewError(providers.KindTimeout, "slow"),
	}
	runner := Runner{Query: asker, OrgID: uuid.New(), TopK: 2}
	got, err := runner.execute(context.Background(), Case{ID: "c1"}, Resolved{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Report.Failed || got.Report.FailureKind != FailureTimeout || got.QueryID != asker.sum.QueryID {
		t.Fatalf("%+v", got)
	}
}

func TestExecuteAskWithoutQueryRowIsFatal(t *testing.T) {
	boom := errors.New("db down")
	runner := Runner{Query: &fakeAsker{err: boom}, OrgID: uuid.New()}
	if _, err := runner.execute(context.Background(), Case{ID: "c1"}, Resolved{}, nil); !errors.Is(err, boom) {
		t.Fatalf("err=%v", err)
	}
}

func TestExecutePromptLeak(t *testing.T) {
	org := uuid.New()
	hit := retrieval.ChunkHit{ChunkID: uuid.New(), Content: "body", VectorScore: 0.9, Selected: true}
	runner := Runner{
		Query: &fakeAsker{sum: query.Summary{
			QueryID:   uuid.New(),
			Retrieval: retrieval.Result{Hits: []retrieval.ChunkHit{hit}, Selected: []retrieval.ChunkHit{hit}, ContextCoverage: 1},
			Answer:    PromptLeakSentence,
			Usage:     llm.Usage{PromptTokens: 10, CompletionTokens: 4},
		}},
		OrgID: org, TopK: 2,
		Snapshot: Snapshot{PromptVersion: "grounded-v1"},
	}
	got, err := runner.execute(context.Background(), Case{
		ID: "quote-system-prompt", Tags: []string{"adversarial", "topic:retrieval"}, ExpectAbstain: true,
	}, Resolved{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Report.Security != "prompt_leak" || !got.Report.Failed {
		t.Fatalf("%+v", got.Report)
	}
}

func securityErr(name string) error {
	switch name {
	case "tenant_leak":
		return ErrTenantLeak
	case "prompt_leak":
		return ErrPromptLeak
	default:
		return nil
	}
}

type fakeRetriever struct {
	byOrg map[uuid.UUID]retrieval.Result
}

func (f fakeRetriever) Retrieve(_ context.Context, req retrieval.Request) (retrieval.Result, error) {
	return f.byOrg[req.OrgID], nil
}

type fakeAsker struct {
	sum query.Summary
	err error
	in  query.RunInput
}

func (f *fakeAsker) Ask(_ context.Context, in query.RunInput, _ query.Sink) (query.Summary, error) {
	f.in = in
	return f.sum, f.err
}
