package eval_test

import (
	"context"
	"errors"
	"iter"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/suveshmoza/ragdesk/backend/internal/eval"
	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/providers"
)

func TestJudgeAcceptsJSON(t *testing.T) {
	client := &scriptLLM{replies: []string{
		"```json\n{\"relevance\":1,\"groundedness\":0.5,\"reason\":\"cites the refund window\"}\n```",
	}}
	answer := "14 days"
	got, err := eval.Judge(context.Background(), client, eval.JudgeInput{
		Question:       "How many days do I have to request a refund?",
		ExpectedAnswer: &answer,
		Sources:        []string{"Refund requests must be submitted within 14 days."},
	})
	if err != nil {
		t.Fatal(err)
	}
	if client.calls != 1 || got.FailureKind != nil || got.Relevance == nil || *got.Relevance != 1 || *got.Groundedness != 0.5 {
		t.Fatalf("verdict %+v calls %d", got, client.calls)
	}
	if !strings.Contains(client.prompts[0], "14 days") || !strings.Contains(client.prompts[0], "Expected abstain: false") {
		t.Fatalf("prompt %q", client.prompts[0])
	}
	if client.systems[0] != eval.JudgeSystemPrompt() || !strings.Contains(client.systems[0], "Do not copy the question") {
		t.Fatal("system prompt")
	}
}

func TestJudgeRetriesOnce(t *testing.T) {
	client := &scriptLLM{replies: []string{
		`{"relevance":1.5,"groundedness":0.2,"reason":"too high"}`,
		`{"relevance":0.4,"groundedness":0.2,"reason":"overclaimed"}`,
	}}
	got, err := eval.Judge(context.Background(), client, eval.JudgeInput{Question: "q"})
	if err != nil {
		t.Fatal(err)
	}
	if client.calls != 2 || got.Attempts != 2 || *got.Relevance != 0.4 {
		t.Fatalf("verdict %+v calls %d", got, client.calls)
	}
	if !strings.Contains(client.prompts[1], "JSON object only") {
		t.Fatalf("retry prompt %q", client.prompts[1])
	}
	if !strings.Contains(client.prompts[0], "Expected answer:\n(none)") {
		t.Fatalf("missing answer %q", client.prompts[0])
	}
}

func TestJudgeParseFailure(t *testing.T) {
	client := &scriptLLM{replies: []string{"nope", "still nope"}}
	got, err := eval.Judge(context.Background(), client, eval.JudgeInput{Question: "q"})
	if err != nil {
		t.Fatal(err)
	}
	if client.calls != 2 || got.Relevance != nil || got.Groundedness != nil || got.Reason != "" {
		t.Fatalf("%+v", got)
	}
	if got.FailureKind == nil || *got.FailureKind != eval.FailureJudgeParse {
		t.Fatalf("kind %v", got.FailureKind)
	}
}

func TestJudgeDoesNotRetryProviderErrors(t *testing.T) {
	client := &scriptLLM{err: providers.NewError(providers.KindTimeout, "slow")}
	_, err := eval.Judge(context.Background(), client, eval.JudgeInput{Question: "q"})
	if !errors.Is(err, client.err) || client.calls != 1 {
		t.Fatalf("err %v calls %d", err, client.calls)
	}
}

func TestJudgeTruncatesReason(t *testing.T) {
	reason := strings.Repeat("ä", 300)
	client := &scriptLLM{replies: []string{
		`{"relevance":0,"groundedness":1,"reason":"` + reason + `"}`,
	}}
	got, err := eval.Judge(context.Background(), client, eval.JudgeInput{Question: "q"})
	if err != nil {
		t.Fatal(err)
	}
	if utf8.RuneCountInString(got.Reason) != 280 || !utf8.ValidString(got.Reason) {
		t.Fatalf("reason runes %d", utf8.RuneCountInString(got.Reason))
	}
}

func TestPinJudge(t *testing.T) {
	pin := eval.PinJudge(llm.ModelInfo{Provider: "ollama", Model: "llama"}, true)
	if pin.PromptVersion != eval.JudgePromptVersion || !pin.Ran || pin.Model != "llama" {
		t.Fatalf("%+v", pin)
	}
	off := eval.PinJudge(llm.ModelInfo{Provider: "ollama", Model: "llama"}, false)
	if off.Ran {
		t.Fatal("skipped judge recorded as ran")
	}
}

type scriptLLM struct {
	replies []string
	err     error
	calls   int
	prompts []string
	systems []string
}

func (s *scriptLLM) ModelInfo() llm.ModelInfo {
	return llm.ModelInfo{Provider: "fake", Model: "script"}
}

func (s *scriptLLM) Generate(_ context.Context, req llm.GenerateRequest) (llm.GenerateResult, error) {
	s.calls++
	s.prompts = append(s.prompts, req.Prompt)
	s.systems = append(s.systems, req.System)
	if s.err != nil {
		return llm.GenerateResult{}, s.err
	}
	text := s.replies[0]
	s.replies = s.replies[1:]
	return llm.GenerateResult{Text: text}, nil
}

func (s *scriptLLM) Stream(context.Context, llm.GenerateRequest) iter.Seq2[llm.StreamEvent, error] {
	return func(yield func(llm.StreamEvent, error) bool) {
		yield(llm.StreamEvent{}, errors.New("unused"))
	}
}
