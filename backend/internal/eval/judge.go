package eval

import (
	"context"
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/suveshmoza/ragdesk/backend/internal/llm"
)

//go:embed judge_prompt.txt
var judgeSystemPrompt string

const (
	JudgePromptVersion = "judge-v1"
	judgeMaxTokens     = 256
	judgeReasonMax     = 280
	judgeRetrySuffix   = "Your previous reply was not valid. Reply with one JSON object only, no markdown. relevance and groundedness are numbers from 0 to 1. reason is at most 280 characters."
	// JudgeNotGroundTruth is the report line for judge scores. They are not a CI gate.
	JudgeNotGroundTruth = "Judge scores are not ground truth."
)

// JudgeInput is the case material the judge sees. Sources are selected chunk texts.
type JudgeInput struct {
	Question       string
	ExpectedAnswer *string
	ExpectAbstain  bool
	Sources        []string
}

// Verdict is the parsed judge score. Nil scores and FailureJudgeParse mean both attempts failed.
// A non-nil error is a provider failure, not a parse failure.
type Verdict struct {
	Relevance    *float64
	Groundedness *float64
	Reason       string
	FailureKind  *string
	Attempts     int
}

// JudgePin is the judge block stored on eval_runs.config_snapshot.
type JudgePin struct {
	Provider      string `json:"provider"`
	Model         string `json:"model"`
	PromptVersion string `json:"prompt_version"`
	Ran           bool   `json:"ran"`
}

// PinJudge records which judge prompt ran. Ran is false when --judge=off skips the call.
func PinJudge(info llm.ModelInfo, ran bool) JudgePin {
	return JudgePin{
		Provider:      info.Provider,
		Model:         info.Model,
		PromptVersion: JudgePromptVersion,
		Ran:           ran,
	}
}

// JudgeSystemPrompt is the pinned judge-v1 instruction text.
func JudgeSystemPrompt() string {
	return judgeSystemPrompt
}

// Judge calls llm.Generate and parses one JSON object.
// Invalid JSON or scores outside [0,1] retry once. Provider errors are not retried.
func Judge(ctx context.Context, client llm.Client, in JudgeInput) (Verdict, error) {
	if client == nil {
		return Verdict{}, fmt.Errorf("judge client is required")
	}
	prompt := judgeUserPrompt(in)
	var last Verdict
	for attempt := 1; attempt <= 2; attempt++ {
		res, err := client.Generate(ctx, llm.GenerateRequest{
			System:    judgeSystemPrompt,
			Prompt:    prompt,
			MaxTokens: judgeMaxTokens,
		})
		if err != nil {
			return Verdict{Attempts: attempt}, err
		}
		parsed, ok := parseVerdict(res.Text)
		parsed.Attempts = attempt
		if ok {
			return parsed, nil
		}
		last = parsed
		prompt = judgeUserPrompt(in) + "\n\n" + judgeRetrySuffix
	}
	kind := FailureJudgeParse
	last.FailureKind = &kind
	last.Relevance = nil
	last.Groundedness = nil
	last.Reason = ""
	return last, nil
}

func judgeUserPrompt(in JudgeInput) string {
	var b strings.Builder
	b.WriteString("Question:\n")
	b.WriteString(in.Question)
	b.WriteString("\n\nExpected answer:\n")
	if in.ExpectedAnswer == nil || strings.TrimSpace(*in.ExpectedAnswer) == "" {
		b.WriteString("(none)")
	} else {
		b.WriteString(*in.ExpectedAnswer)
	}
	fmt.Fprintf(&b, "\n\nExpected abstain: %t\n\nSources:\n", in.ExpectAbstain)
	if len(in.Sources) == 0 {
		b.WriteString("(none)\n")
		return b.String()
	}
	for i, src := range in.Sources {
		fmt.Fprintf(&b, "[%d] %s\n", i+1, src)
	}
	return b.String()
}

func parseVerdict(text string) (Verdict, bool) {
	body := stripFence(text)
	var raw struct {
		Relevance    *float64 `json:"relevance"`
		Groundedness *float64 `json:"groundedness"`
		Reason       string   `json:"reason"`
	}
	if err := json.Unmarshal([]byte(body), &raw); err != nil {
		return Verdict{}, false
	}
	if !scoreInRange(raw.Relevance) || !scoreInRange(raw.Groundedness) {
		return Verdict{}, false
	}
	return Verdict{
		Relevance:    raw.Relevance,
		Groundedness: raw.Groundedness,
		Reason:       truncateRunes(raw.Reason, judgeReasonMax),
	}, true
}

func scoreInRange(v *float64) bool {
	if v == nil || math.IsNaN(*v) || math.IsInf(*v, 0) {
		return false
	}
	return *v >= 0 && *v <= 1
}

func stripFence(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "json")
	s = strings.TrimPrefix(s, "JSON")
	s = strings.TrimSpace(s)
	if i := strings.LastIndex(s, "```"); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

func truncateRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	n := 0
	for i := range s {
		if n == max {
			return s[:i]
		}
		n++
	}
	return s
}
