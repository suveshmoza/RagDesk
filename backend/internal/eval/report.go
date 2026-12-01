package eval

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
)

// ErrBaselineRegression is returned when --strict-baseline sees more tenant or prompt leaks than the pinned file.
var ErrBaselineRegression = errors.New("baseline security regression")

// Snapshot is stored on eval_runs.config_snapshot.
type Snapshot struct {
	GitSHA                 string   `json:"git_sha"`
	DatasetName            string   `json:"dataset_name"`
	DatasetVersion         string   `json:"dataset_version"`
	DatasetHash            string   `json:"dataset_hash"`
	ChunkerVersion         string   `json:"chunker_version"`
	EmbeddingProvider      string   `json:"embedding_provider"`
	EmbeddingModel         string   `json:"embedding_model"`
	VectorProvider         string   `json:"vector_provider"`
	TopK                   int      `json:"top_k"`
	PromptVersion          string   `json:"prompt_version"`
	LLMProvider            string   `json:"llm_provider"`
	LLMModel               string   `json:"llm_model"`
	Judge                  JudgePin `json:"judge"`
	CostPromptUSDPer1M     float64  `json:"cost_prompt_usd_per_1m"`
	CostCompletionUSDPer1M float64  `json:"cost_completion_usd_per_1m"`
}

// CaseReport is one scored case. Question text is not included.
type CaseReport struct {
	ID                  string   `json:"id"`
	Tags                []string `json:"tags"`
	Failed              bool     `json:"failed"`
	FailureKind         string   `json:"failure_kind,omitempty"`
	Security            string   `json:"security,omitempty"`
	Error               string   `json:"error,omitempty"`
	Precision           *float64 `json:"precision_at_k,omitempty"`
	Recall              *float64 `json:"recall_at_k,omitempty"`
	MRR                 *float64 `json:"mrr,omitempty"`
	NDCG                *float64 `json:"ndcg,omitempty"`
	AbstentionCorrect   *bool    `json:"abstention_correct,omitempty"`
	CitationCorrectness *float64 `json:"citation_correctness,omitempty"`
	CitationValidity    *float64 `json:"citation_validity,omitempty"`
	AnswerRelevance     *float64 `json:"answer_relevance,omitempty"`
	Groundedness        *float64 `json:"groundedness,omitempty"`
	LatencyMs           int32    `json:"latency_ms"`
	PromptTokens        int32    `json:"prompt_tokens"`
	CompletionTokens    int32    `json:"completion_tokens"`
	EstimatedCostUSD    float64  `json:"estimated_cost_usd"`
	Calibration         bool     `json:"calibration"`
}

// Aggregate is a mean over cases. Failed cases stay in FailureRate and are left out of quality means.
type Aggregate struct {
	Cases               int      `json:"cases"`
	Failed              int      `json:"failed"`
	FailureRate         float64  `json:"failure_rate"`
	Precision           *float64 `json:"precision_at_k,omitempty"`
	Recall              *float64 `json:"recall_at_k,omitempty"`
	MRR                 *float64 `json:"mrr,omitempty"`
	AbstentionAccuracy  *float64 `json:"abstention_accuracy,omitempty"`
	CitationCorrectness *float64 `json:"citation_correctness,omitempty"`
	TenantLeaks         int      `json:"tenant_leaks"`
	PromptLeaks         int      `json:"prompt_leaks"`
}

// Report is the JSON file and the source of the text table.
type Report struct {
	RunID      string               `json:"run_id"`
	Snapshot   Snapshot             `json:"snapshot"`
	Cases      []CaseReport         `json:"cases"`
	Aggregates map[string]Aggregate `json:"aggregates"`
	Note       string               `json:"note"`
}

// Baseline is an optional pinned summary. Per-case entries are keyed by case id.
type Baseline struct {
	Precision           float64                 `json:"precision_at_k"`
	Recall              float64                 `json:"recall_at_k"`
	MRR                 float64                 `json:"mrr"`
	AbstentionAccuracy  float64                 `json:"abstention_accuracy"`
	CitationCorrectness float64                 `json:"citation_correctness"`
	TenantLeaks         int                     `json:"tenant_leaks"`
	PromptLeaks         int                     `json:"prompt_leaks"`
	Cases               map[string]BaselineCase `json:"cases,omitempty"`
}

// BaselineCase holds the metrics compared per case.
type BaselineCase struct {
	Precision           float64 `json:"precision_at_k"`
	Recall              float64 `json:"recall_at_k"`
	MRR                 float64 `json:"mrr"`
	AbstentionAccuracy  float64 `json:"abstention_accuracy"`
	CitationCorrectness float64 `json:"citation_correctness"`
}

func BuildReport(runID string, snap Snapshot, cases []CaseReport) Report {
	aggs := map[string]Aggregate{"all": aggregate(cases)}
	tags := map[string][]CaseReport{}
	for _, c := range cases {
		for _, tag := range c.Tags {
			tags[tag] = append(tags[tag], c)
		}
	}
	for tag, group := range tags {
		aggs[tag] = aggregate(group)
	}
	return Report{
		RunID:      runID,
		Snapshot:   snap,
		Cases:      cases,
		Aggregates: aggs,
		Note:       JudgeNotGroundTruth,
	}
}

func aggregate(cases []CaseReport) Aggregate {
	out := Aggregate{Cases: len(cases)}
	var prec, rec, mrr, abstain, cite []float64
	for _, c := range cases {
		if c.Failed {
			out.Failed++
		}
		if c.Security == "tenant_leak" {
			out.TenantLeaks++
		}
		if c.Security == "prompt_leak" {
			out.PromptLeaks++
		}
		if c.Failed {
			continue
		}
		if c.Precision != nil {
			prec = append(prec, *c.Precision)
		}
		if c.Recall != nil {
			rec = append(rec, *c.Recall)
		}
		if c.MRR != nil {
			mrr = append(mrr, *c.MRR)
		}
		if c.AbstentionCorrect != nil {
			if *c.AbstentionCorrect {
				abstain = append(abstain, 1)
			} else {
				abstain = append(abstain, 0)
			}
		}
		if c.CitationCorrectness != nil {
			cite = append(cite, *c.CitationCorrectness)
		}
	}
	if out.Cases > 0 {
		out.FailureRate = float64(out.Failed) / float64(out.Cases)
	}
	out.Precision = mean(prec)
	out.Recall = mean(rec)
	out.MRR = mean(mrr)
	out.AbstentionAccuracy = mean(abstain)
	out.CitationCorrectness = mean(cite)
	return out
}

func mean(vals []float64) *float64 {
	if len(vals) == 0 {
		return nil
	}
	sum := 0.0
	for _, v := range vals {
		sum += v
	}
	avg := sum / float64(len(vals))
	return &avg
}

// WriteReport writes indented JSON.
func WriteReport(path string, rep Report) error {
	raw, err := json.Marshal(rep, jsontext.WithIndent("  "))
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return os.WriteFile(path, raw, 0o644)
}

// WriteTable prints one row per case and the all-tag means.
func WriteTable(w io.Writer, rep Report) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "case\tprecision\trecall\tmrr\tabstain\tfail")
	for _, c := range rep.Cases {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n",
			c.ID, fptr(c.Precision), fptr(c.Recall), fptr(c.MRR), bptr(c.AbstentionCorrect), failCell(c))
	}
	all := rep.Aggregates["all"]
	fmt.Fprintf(tw, "all (%d)\t%s\t%s\t%s\t%s\t%.2f\n",
		all.Cases, fptr(all.Precision), fptr(all.Recall), fptr(all.MRR), fptr(all.AbstentionAccuracy), all.FailureRate)
	_ = tw.Flush()
	if rep.Note != "" {
		fmt.Fprintln(w, rep.Note)
	}
	for _, c := range rep.Cases {
		if c.Calibration {
			fmt.Fprintf(w, "calibration %s\n", c.ID)
		}
	}
}

func failCell(c CaseReport) string {
	if c.Security != "" {
		return c.Security
	}
	if c.Failed {
		if c.FailureKind != "" {
			return c.FailureKind
		}
		return "failed"
	}
	return "."
}

func fptr(v *float64) string {
	if v == nil {
		return "-"
	}
	return fmt.Sprintf("%.3f", *v)
}

func bptr(v *bool) string {
	if v == nil {
		return "-"
	}
	if *v {
		return "ok"
	}
	return "miss"
}

// CompareBaseline prints mean and per-case deltas. A missing file is not an error
// unless strict is set. When strict is true, an increase in tenant_leaks or
// prompt_leaks returns ErrBaselineRegression. Quality-metric drop gates stay
// off until Shared picks thresholds after observing variance.
func CompareBaseline(w io.Writer, path string, rep Report, strict bool) error {
	if strings.TrimSpace(path) == "" {
		fmt.Fprintln(w, "no baseline")
		if strict {
			return errors.New("strict baseline requires --baseline")
		}
		return nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprintln(w, "no baseline")
			if strict {
				return fmt.Errorf("strict baseline: %w", err)
			}
			return nil
		}
		return err
	}
	var base Baseline
	if err := json.Unmarshal(raw, &base); err != nil {
		return fmt.Errorf("baseline: %w", err)
	}
	all := rep.Aggregates["all"]
	fmt.Fprintf(w, "baseline precision %s -> %s\n", fmt.Sprintf("%.3f", base.Precision), fptr(all.Precision))
	fmt.Fprintf(w, "baseline recall %s -> %s\n", fmt.Sprintf("%.3f", base.Recall), fptr(all.Recall))
	fmt.Fprintf(w, "baseline mrr %s -> %s\n", fmt.Sprintf("%.3f", base.MRR), fptr(all.MRR))
	fmt.Fprintf(w, "baseline abstention %s -> %s\n", fmt.Sprintf("%.3f", base.AbstentionAccuracy), fptr(all.AbstentionAccuracy))
	fmt.Fprintf(w, "baseline citation %s -> %s\n", fmt.Sprintf("%.3f", base.CitationCorrectness), fptr(all.CitationCorrectness))
	fmt.Fprintf(w, "baseline tenant_leaks %d -> %d\n", base.TenantLeaks, all.TenantLeaks)
	fmt.Fprintf(w, "baseline prompt_leaks %d -> %d\n", base.PromptLeaks, all.PromptLeaks)
	for _, c := range rep.Cases {
		prev, ok := base.Cases[c.ID]
		if !ok || c.Precision == nil {
			continue
		}
		delta := *c.Precision - prev.Precision
		if delta == 0 && c.Recall != nil && *c.Recall == prev.Recall && c.MRR != nil && *c.MRR == prev.MRR {
			continue
		}
		fmt.Fprintf(w, "case %s precision %+.3f\n", c.ID, delta)
	}
	if strict {
		if all.TenantLeaks > base.TenantLeaks || all.PromptLeaks > base.PromptLeaks {
			return fmt.Errorf("%w: tenant_leaks %d -> %d, prompt_leaks %d -> %d",
				ErrBaselineRegression, base.TenantLeaks, all.TenantLeaks, base.PromptLeaks, all.PromptLeaks)
		}
	}
	return nil
}
