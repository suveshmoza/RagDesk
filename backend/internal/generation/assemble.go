// Package generation assembles versioned grounded prompts and applies
// answerability thresholds before the LLM is called.
//
// AnswerabilityScore = 0.5*ContextCoverage + 0.5*clamp(topScore, 0, 1).
// It is a raw heuristic for persistence and UI “context coverage,” not a
// calibrated probability of correctness. Changing the formula or templates
// requires bumping PromptVersion.
package generation

import (
	"bytes"
	"embed"
	"fmt"
	"math"
	"strings"
	"text/template"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/platform/config"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
)

const (
	DefaultPromptVersion = "grounded-v1"
	AbstentionMessage    = "I do not have enough information in the knowledge base to answer that."
)

//go:embed templates/grounded-v1/*.txt
var templateFS embed.FS

// Reason is a stable abstention cause for metrics (never question text).
type Reason string

const (
	ReasonNone        Reason = ""
	ReasonNoContext   Reason = "no_context"
	ReasonLowCoverage Reason = "low_coverage"
	ReasonLowTopScore Reason = "low_score"
)

// Decision is the output of Decide: either abstain or a ready-to-send prompt.
type Decision struct {
	Abstained          bool
	Reason             Reason
	Message            string
	PromptVersion      string
	System             string
	UserPrompt         string
	AnswerabilityScore float64
	ContextCoverage    float64
	TopScore           float64
	SelectedCount      int
	CitationIDs        []uuid.UUID
}

// AssembleInput feeds Decide. Nil MinCoverage/MinTopScore use assembler config defaults.
type AssembleInput struct {
	Question      string
	Result        retrieval.Result
	PromptVersion string
	MinCoverage   *float64
	MinTopScore   *float64
}

// Assembler holds versioned templates and answerability thresholds.
type Assembler struct {
	promptVersion string
	minCoverage   float64
	minTopScore   float64
	maxTokens     int
	systemTmpl    *template.Template
	userTmpl      *template.Template
}

type userVars struct {
	ContextBlock string
	Question     string
}

// NewAssembler loads embedded templates for cfg.Generation.PromptVersion.
func NewAssembler(cfg config.Config) (*Assembler, error) {
	version := strings.TrimSpace(cfg.Generation.PromptVersion)
	if version == "" {
		version = DefaultPromptVersion
	}
	sysRaw, err := templateFS.ReadFile("templates/" + version + "/system.txt")
	if err != nil {
		return nil, fmt.Errorf("prompt templates for %q: %w", version, err)
	}
	userRaw, err := templateFS.ReadFile("templates/" + version + "/user.txt")
	if err != nil {
		return nil, fmt.Errorf("prompt templates for %q: %w", version, err)
	}
	sysTmpl, err := template.New("system").Parse(string(sysRaw))
	if err != nil {
		return nil, fmt.Errorf("parse system template: %w", err)
	}
	userTmpl, err := template.New("user").Parse(string(userRaw))
	if err != nil {
		return nil, fmt.Errorf("parse user template: %w", err)
	}
	minCov := cfg.Generation.AnswerabilityMinCoverage
	if minCov < 0 {
		minCov = 0.15
	}
	minTop := cfg.Generation.AnswerabilityMinTopScore
	if minTop < 0 {
		minTop = 0.25
	}
	maxTok := cfg.Generation.MaxTokens
	if maxTok <= 0 {
		maxTok = 1024
	}
	return &Assembler{
		promptVersion: version,
		minCoverage:   minCov,
		minTopScore:   minTop,
		maxTokens:     maxTok,
		systemTmpl:    sysTmpl,
		userTmpl:      userTmpl,
	}, nil
}

// Decide applies hard abstention thresholds, then builds prompts when answering.
func (a *Assembler) Decide(in AssembleInput) (Decision, error) {
	if a == nil {
		return Decision{}, fmt.Errorf("assembler is nil")
	}
	version := a.promptVersion
	if v := strings.TrimSpace(in.PromptVersion); v != "" {
		version = v
	}
	minCov := a.minCoverage
	if in.MinCoverage != nil {
		minCov = *in.MinCoverage
	}
	minTop := a.minTopScore
	if in.MinTopScore != nil {
		minTop = *in.MinTopScore
	}

	selected := in.Result.Selected
	coverage := in.Result.ContextCoverage
	topScore := topSelectedScore(selected)
	score := answerabilityScore(coverage, topScore)

	base := Decision{
		PromptVersion:      version,
		AnswerabilityScore: score,
		ContextCoverage:    coverage,
		TopScore:           topScore,
		SelectedCount:      len(selected),
	}

	if len(selected) == 0 {
		return abstain(base, ReasonNoContext), nil
	}
	if coverage < minCov {
		return abstain(base, ReasonLowCoverage), nil
	}
	if topScore < minTop {
		return abstain(base, ReasonLowTopScore), nil
	}

	block := buildContextBlock(selected)
	var sysBuf, userBuf bytes.Buffer
	if err := a.systemTmpl.Execute(&sysBuf, nil); err != nil {
		return Decision{}, fmt.Errorf("execute system template: %w", err)
	}
	if err := a.userTmpl.Execute(&userBuf, userVars{
		ContextBlock: block,
		Question:     in.Question,
	}); err != nil {
		return Decision{}, fmt.Errorf("execute user template: %w", err)
	}

	ids := make([]uuid.UUID, len(selected))
	for i, h := range selected {
		ids[i] = h.ChunkID
	}
	base.Abstained = false
	base.Reason = ReasonNone
	base.System = strings.TrimSpace(sysBuf.String())
	base.UserPrompt = strings.TrimSpace(userBuf.String())
	base.CitationIDs = ids
	return base, nil
}

// ToGenerateRequest maps a non-abstain Decision to llm.GenerateRequest.
// ok is false when Abstained. maxTokens <= 0 uses assembler default.
func (a *Assembler) ToGenerateRequest(d Decision, maxTokens int) (llm.GenerateRequest, bool) {
	if d.Abstained {
		return llm.GenerateRequest{}, false
	}
	if maxTokens <= 0 {
		if a != nil {
			maxTokens = a.maxTokens
		} else {
			maxTokens = 1024
		}
	}
	return llm.GenerateRequest{
		System:    d.System,
		Prompt:    d.UserPrompt,
		MaxTokens: maxTokens,
	}, true
}

func abstain(base Decision, reason Reason) Decision {
	base.Abstained = true
	base.Reason = reason
	base.Message = AbstentionMessage
	base.System = ""
	base.UserPrompt = ""
	base.CitationIDs = nil
	return base
}

func topSelectedScore(selected []retrieval.ChunkHit) float64 {
	if len(selected) == 0 {
		return 0
	}
	best := math.Inf(-1)
	for _, h := range selected {
		s := h.VectorScore
		if h.RerankScore != nil {
			s = *h.RerankScore
		}
		if s > best {
			best = s
		}
	}
	if math.IsInf(best, -1) {
		return 0
	}
	return best
}

func answerabilityScore(coverage, topScore float64) float64 {
	return 0.5*clamp01(coverage) + 0.5*clamp01(topScore)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func buildContextBlock(selected []retrieval.ChunkHit) string {
	var b strings.Builder
	for i, h := range selected {
		if i > 0 {
			b.WriteByte('\n')
		}
		heading := h.HeadingPath
		if strings.TrimSpace(heading) == "" {
			heading = "(none)"
		}
		content := neutralizeSourceClose(h.Content)
		fmt.Fprintf(&b, "<source id=%q>\ntitle: %s\nheading: %s\n%s\n</source>",
			h.ChunkID.String(), h.DocumentTitle, heading, content)
	}
	return b.String()
}

func neutralizeSourceClose(content string) string {
	// Prevent document text from closing the source delimiter early.
	return strings.ReplaceAll(content, "</source>", "</ source>")
}
