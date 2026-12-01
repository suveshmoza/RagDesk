package query

import (
	"context"
	"errors"
	"iter"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
)

type fakeRepo struct {
	mu       sync.Mutex
	created  []NewQuery
	finishes []Finish
}

func (r *fakeRepo) Create(_ context.Context, q NewQuery) (Query, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.created = append(r.created, q)
	return Query{ID: uuid.New(), OrgID: q.OrgID, UserID: q.UserID, Question: q.Question, Origin: q.Origin}, nil
}

func (r *fakeRepo) Finish(_ context.Context, _, _ uuid.UUID, f Finish) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.finishes = append(r.finishes, f)
	return nil
}

type fakeRetriever struct {
	res retrieval.Result
	err error
	req retrieval.Request
}

func (f *fakeRetriever) Retrieve(_ context.Context, req retrieval.Request) (retrieval.Result, error) {
	f.req = req
	return f.res, f.err
}

type fakeAssembler struct {
	decision generation.Decision
	in       generation.AssembleInput
}

func (f *fakeAssembler) Decide(in generation.AssembleInput) (generation.Decision, error) {
	f.in = in
	return f.decision, nil
}

func (f *fakeAssembler) ToGenerateRequest(generation.Decision, int) (llm.GenerateRequest, bool) {
	return llm.GenerateRequest{Prompt: "p"}, true
}

type fakeLLM struct {
	events   []llm.StreamEvent
	startErr error
	afterErr error // yielded after events (mid-stream failure)
}

func (f fakeLLM) ModelInfo() llm.ModelInfo { return llm.ModelInfo{Provider: "fake", Model: "m"} }

func (f fakeLLM) Generate(context.Context, llm.GenerateRequest) (llm.GenerateResult, error) {
	return llm.GenerateResult{}, errors.New("unused")
}

func (f fakeLLM) Stream(context.Context, llm.GenerateRequest) iter.Seq2[llm.StreamEvent, error] {
	return func(yield func(llm.StreamEvent, error) bool) {
		if f.startErr != nil {
			yield(llm.StreamEvent{}, f.startErr)
			return
		}
		for _, ev := range f.events {
			if !yield(ev, nil) {
				return
			}
		}
		if f.afterErr != nil {
			yield(llm.StreamEvent{}, f.afterErr)
		}
	}
}

type recordSink struct {
	names  []string
	failOn string // event name that returns an error
}

func (s *recordSink) push(name string) error {
	s.names = append(s.names, name)
	if name == s.failOn {
		return errors.New("write failed")
	}
	return nil
}

func (s *recordSink) Meta(MetaEvent) error                    { return s.push("meta") }
func (s *recordSink) Token(string) error                      { return s.push("token") }
func (s *recordSink) Citation(generation.TrustedSource) error { return s.push("citation") }
func (s *recordSink) Done(DoneEvent) error                    { return s.push("done") }
func (s *recordSink) Error(string, string) error              { return s.push("error") }

func tok(s string) llm.StreamEvent { return llm.StreamEvent{Token: &s} }

type harness struct {
	svc   *Service
	repo  *fakeRepo
	retr  *fakeRetriever
	asm   *fakeAssembler
	chunk retrieval.ChunkHit
}

func newHarness(client fakeLLM) harness {
	chunk := retrieval.ChunkHit{ChunkID: uuid.New(), DocumentID: uuid.New(), Content: "body", Selected: true}
	repo := &fakeRepo{}
	retr := &fakeRetriever{res: retrieval.Result{Hits: []retrieval.ChunkHit{chunk}, Selected: []retrieval.ChunkHit{chunk}}}
	asm := &fakeAssembler{decision: generation.Decision{
		PromptVersion:      "grounded-v1",
		AnswerabilityScore: 0.8,
		CitationIDs:        []uuid.UUID{chunk.ChunkID},
	}}
	return harness{svc: NewService(repo, retr, asm, client, nil), repo: repo, retr: retr, asm: asm, chunk: chunk}
}

func (h harness) in() RunInput {
	userID := uuid.New()
	return RunInput{OrgID: uuid.New(), UserID: &userID, Question: "q?"}
}

func (h harness) onlyFinish(t *testing.T) Finish {
	t.Helper()
	if len(h.repo.finishes) != 1 {
		t.Fatalf("finish writes=%d, want exactly 1", len(h.repo.finishes))
	}
	return h.repo.finishes[0]
}

func TestAskCompletesWithCitation(t *testing.T) {
	h := newHarness(fakeLLM{})
	cite := "[cite:" + h.chunk.ChunkID.String() + "]"
	h.svc.llm = fakeLLM{events: []llm.StreamEvent{tok("see "), tok(cite), {Done: &llm.Usage{PromptTokens: 5, CompletionTokens: 2}}}}
	sink := &recordSink{}

	sum, err := h.svc.Ask(context.Background(), h.in(), sink)
	if err != nil {
		t.Fatal(err)
	}
	fin := h.onlyFinish(t)
	if fin.Status != StatusCompleted || fin.ErrorCode != "" || fin.PromptTokens != 5 || fin.CompletionTokens != 2 || fin.Abstained {
		t.Fatalf("%+v", fin)
	}
	if fin.AnswerabilityScore == nil || *fin.AnswerabilityScore != 0.8 {
		t.Fatalf("score=%v", fin.AnswerabilityScore)
	}
	want := []string{"meta", "token", "token", "citation", "done"}
	if len(sink.names) != len(want) {
		t.Fatalf("events=%v", sink.names)
	}
	for i := range want {
		if sink.names[i] != want[i] {
			t.Fatalf("events=%v", sink.names)
		}
	}
	if sum.QueryID == uuid.Nil || sum.Answer != fin.Answer || sum.Usage.PromptTokens != 5 || len(sum.Retrieval.Selected) != 1 {
		t.Fatalf("%+v", sum)
	}
	if got := h.repo.created[0].Origin; got != OriginLive {
		t.Fatalf("origin=%q", got)
	}
}

func TestAskEvalOriginAndOverrides(t *testing.T) {
	h := newHarness(fakeLLM{events: []llm.StreamEvent{tok("hi")}})
	in := h.in()
	in.Origin = OriginEval
	in.TopK = 7
	in.PromptVersion = "grounded-v2"

	if _, err := h.svc.Ask(context.Background(), in, DiscardSink{}); err != nil {
		t.Fatal(err)
	}
	if h.repo.created[0].Origin != OriginEval {
		t.Fatalf("origin=%q", h.repo.created[0].Origin)
	}
	if h.retr.req.TopK != 7 || h.retr.req.QueryID == nil {
		t.Fatalf("%+v", h.retr.req)
	}
	if h.asm.in.PromptVersion != "grounded-v2" {
		t.Fatalf("prompt version=%q", h.asm.in.PromptVersion)
	}
}

func TestAskRejectsUnknownOrigin(t *testing.T) {
	h := newHarness(fakeLLM{})
	in := h.in()
	in.Origin = "cron"
	sum, err := h.svc.Ask(context.Background(), in, DiscardSink{})
	if !errors.Is(err, ErrInvalidOrigin) || sum.QueryID != uuid.Nil || len(h.repo.created) != 0 {
		t.Fatalf("err=%v sum=%+v created=%d", err, sum, len(h.repo.created))
	}
}

func TestAskAbstain(t *testing.T) {
	h := newHarness(fakeLLM{})
	h.asm.decision = generation.Decision{Abstained: true, Message: "no idea", AnswerabilityScore: 0.1}
	sink := &recordSink{}

	sum, err := h.svc.Ask(context.Background(), h.in(), sink)
	if err != nil {
		t.Fatal(err)
	}
	fin := h.onlyFinish(t)
	if fin.Status != StatusCompleted || !fin.Abstained || fin.Answer != "no idea" {
		t.Fatalf("%+v", fin)
	}
	if got := sink.names; len(got) != 3 || got[0] != "meta" || got[1] != "token" || got[2] != "done" {
		t.Fatalf("events=%v", got)
	}
	if sum.Answer != "no idea" {
		t.Fatalf("%+v", sum)
	}
}

func TestAskRetrievalFailure(t *testing.T) {
	h := newHarness(fakeLLM{})
	h.retr.err = errors.New("db exploded")
	sink := &recordSink{}

	sum, err := h.svc.Ask(context.Background(), h.in(), sink)
	if err == nil || sum.QueryID == uuid.Nil {
		t.Fatalf("err=%v sum=%+v", err, sum)
	}
	fin := h.onlyFinish(t)
	if fin.Status != StatusFailed || fin.ErrorCode != CodeRetrievalFailed || fin.AnswerabilityScore != nil {
		t.Fatalf("%+v", fin)
	}
	if len(sink.names) != 1 || sink.names[0] != "error" {
		t.Fatalf("events=%v", sink.names)
	}
}

func TestAskProviderStartFailure(t *testing.T) {
	h := newHarness(fakeLLM{startErr: providers.NewError(providers.KindTimeout, "slow")})

	_, err := h.svc.Ask(context.Background(), h.in(), DiscardSink{})
	if providers.KindOf(err) != providers.KindTimeout {
		t.Fatalf("err=%v", err)
	}
	fin := h.onlyFinish(t)
	if fin.Status != StatusFailed || fin.ErrorCode != CodeProviderTimeout || fin.AnswerabilityScore == nil {
		t.Fatalf("%+v", fin)
	}
}

func TestAskMidStreamFailureKeepsPartialAnswer(t *testing.T) {
	h := newHarness(fakeLLM{
		events: []llm.StreamEvent{
			tok("partial"),
			{Done: &llm.Usage{PromptTokens: 3, CompletionTokens: 1}},
		},
		afterErr: providers.NewError(providers.KindUnavailable, "gone"),
	})

	if _, err := h.svc.Ask(context.Background(), h.in(), DiscardSink{}); err == nil {
		t.Fatal("expected error")
	}
	fin := h.onlyFinish(t)
	if fin.Status != StatusFailed || fin.ErrorCode != CodeProviderUnavailable || fin.Answer != "partial" || fin.PromptTokens != 3 {
		t.Fatalf("%+v", fin)
	}
}

func TestAskClientGoneIsCancelled(t *testing.T) {
	for _, failOn := range []string{"meta", "token", "done"} {
		t.Run(failOn, func(t *testing.T) {
			h := newHarness(fakeLLM{events: []llm.StreamEvent{tok("x")}})
			sink := &recordSink{failOn: failOn}

			sum, err := h.svc.Ask(context.Background(), h.in(), sink)
			if err == nil {
				t.Fatal("expected error")
			}
			fin := h.onlyFinish(t)
			if fin.Status != StatusCancelled || fin.ErrorCode != CodeCancelled {
				t.Fatalf("%+v", fin)
			}
			if sum.Outcome.Status != StatusCancelled {
				t.Fatalf("%+v", sum.Outcome)
			}
		})
	}
}

func TestAskContextCancelledIsCancelled(t *testing.T) {
	h := newHarness(fakeLLM{events: []llm.StreamEvent{tok("x")}})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := h.svc.Ask(ctx, h.in(), DiscardSink{}); err == nil {
		t.Fatal("expected error")
	}
	fin := h.onlyFinish(t)
	if fin.Status != StatusCancelled || fin.ErrorCode != CodeCancelled {
		t.Fatalf("%+v", fin)
	}
}
