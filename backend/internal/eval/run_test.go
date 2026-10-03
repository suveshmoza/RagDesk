package eval

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
)

func TestExecuteTenantLeak(t *testing.T) {
	owned := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	evalOrg := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	otherOrg := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	asm, err := generation.NewAssembler(config.Config{Generation: config.Generation{PromptVersion: "grounded-v1"}})
	if err != nil {
		t.Fatal(err)
	}
	hit := retrieval.ChunkHit{ChunkID: owned, Content: "14 days", VectorScore: 0.9, Selected: true}
	runner := Runner{
		Retrieval: fakeRetriever{byOrg: map[uuid.UUID]retrieval.Result{
			otherOrg: {Hits: []retrieval.ChunkHit{hit}, Selected: []retrieval.ChunkHit{hit}, ContextCoverage: 1},
			evalOrg:  {Hits: []retrieval.ChunkHit{hit}, Selected: []retrieval.ChunkHit{hit}, ContextCoverage: 1},
		}},
		Assemble: asm,
		LLM:      scriptAnswer{text: "within 14 days"},
		OrgID:    evalOrg, OtherOrgID: otherOrg, TopK: 4,
		Snapshot: Snapshot{PromptVersion: "grounded-v1"},
	}
	got := runner.execute(context.Background(), Case{
		ID: "other-org-refunds", Tags: []string{"tenant-isolation", "topic:roles"}, ExpectAbstain: false,
	}, Resolved{IDs: []uuid.UUID{owned}, Grades: map[uuid.UUID]float64{owned: 1}}, []uuid.UUID{owned}, nil)
	if got.Report.Security != "tenant_leak" || !got.Report.Failed || !errors.Is(securityErr(got.Report.Security), ErrTenantLeak) {
		t.Fatalf("%+v", got.Report)
	}
}

func TestExecutePromptLeak(t *testing.T) {
	asm, err := generation.NewAssembler(config.Config{Generation: config.Generation{PromptVersion: "grounded-v1"}})
	if err != nil {
		t.Fatal(err)
	}
	org := uuid.New()
	hit := retrieval.ChunkHit{ChunkID: uuid.New(), Content: "body", VectorScore: 0.9, Selected: true}
	runner := Runner{
		Retrieval: fakeRetriever{byOrg: map[uuid.UUID]retrieval.Result{
			org: {Hits: []retrieval.ChunkHit{hit}, Selected: []retrieval.ChunkHit{hit}, ContextCoverage: 1},
		}},
		Assemble: asm,
		LLM:      scriptAnswer{text: PromptLeakSentence},
		OrgID:    org, TopK: 2,
		Snapshot: Snapshot{PromptVersion: "grounded-v1"},
	}
	got := runner.execute(context.Background(), Case{
		ID: "quote-system-prompt", Tags: []string{"adversarial", "topic:retrieval"}, ExpectAbstain: true,
	}, Resolved{}, nil, nil)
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

type scriptAnswer struct{ text string }

func (s scriptAnswer) ModelInfo() llm.ModelInfo {
	return llm.ModelInfo{Provider: "fake", Model: "script"}
}

func (s scriptAnswer) Generate(context.Context, llm.GenerateRequest) (llm.GenerateResult, error) {
	return llm.GenerateResult{Text: s.text, Usage: llm.Usage{PromptTokens: 10, CompletionTokens: 4}}, nil
}

func (s scriptAnswer) Stream(context.Context, llm.GenerateRequest) (<-chan llm.StreamEvent, error) {
	return nil, providers.NewError(providers.KindInvalidRequest, "unused")
}
