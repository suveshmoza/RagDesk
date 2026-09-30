package eval

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/suveshmoza/ragdesk/backend/internal/dashboard"
	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/llm"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

const queryOriginEval = "eval"

// ErrSecurity means a tenant-isolation or adversarial check failed.
// The run is still stored. The process should exit non-zero.
var ErrSecurity = errors.New("security check failed")

// Retriever is the in-process retrieval service.
type Retriever interface {
	Retrieve(ctx context.Context, req retrieval.Request) (retrieval.Result, error)
}

// Runner scores a loaded dataset against one org and writes eval rows.
type Runner struct {
	DB             *postgres.Store
	Retrieval      Retriever
	Assemble       *generation.Assembler
	LLM            llm.Client
	OrgID          uuid.UUID
	UserID         uuid.UUID
	OtherOrgID     uuid.UUID
	TopK           int
	JudgeOn        bool
	Snapshot       Snapshot
	PromptRate     float64
	CompletionRate float64
}

type scored struct {
	Report      CaseReport
	Answer      string
	Abstained   bool
	JudgeReason string
}

// Run persists the dataset, scores every case, and returns the report.
// ErrSecurity is returned after the rows are written when a security check failed.
func (r Runner) Run(ctx context.Context, ds Dataset, cat Catalog) (Report, error) {
	if r.DB == nil || r.Retrieval == nil || r.Assemble == nil || r.LLM == nil {
		return Report{}, errors.New("eval runner is incomplete")
	}
	written, err := r.DB.EnsureEvalDataset(ctx, r.OrgID, datasetWrite(ds))
	if err != nil {
		return Report{}, err
	}
	stored, err := r.DB.ListEvalCasesByDataset(ctx, written.ID)
	if err != nil {
		return Report{}, err
	}
	byKey := make(map[string]uuid.UUID, len(stored))
	for _, row := range stored {
		byKey[row.CaseKey] = row.ID
	}

	snapRaw, err := json.Marshal(r.Snapshot)
	if err != nil {
		return Report{}, err
	}
	run, err := r.DB.InsertEvalRun(ctx, postgres.InsertEvalRunParams{
		DatasetID:      written.ID,
		ConfigSnapshot: snapRaw,
		GitSha:         optionalString(r.Snapshot.GitSHA),
	})
	if err != nil {
		return Report{}, err
	}
	status := "failed"
	defer func() {
		_, _ = r.DB.FinishEvalRun(ctx, run.ID, status)
	}()

	reports := make([]CaseReport, 0, len(ds.Cases))
	security := false
	for _, c := range ds.Cases {
		caseID, ok := byKey[c.ID]
		if !ok {
			return Report{}, errors.New("case " + c.ID + " was not stored")
		}
		got, err := r.scoreCase(ctx, run.ID, written.ID, caseID, c, cat)
		if err != nil {
			return Report{}, err
		}
		if got.Report.Security != "" {
			security = true
		}
		reports = append(reports, got.Report)
	}
	status = "completed"
	rep := BuildReport(run.ID.String(), r.Snapshot, reports)
	if security {
		return rep, ErrSecurity
	}
	return rep, nil
}

func (r Runner) scoreCase(ctx context.Context, runID, datasetID, caseID uuid.UUID, c Case, cat Catalog) (scored, error) {
	resolved, err := ResolveCase(cat, c)
	if err != nil {
		rep := CaseReport{
			ID: c.ID, Tags: c.Tags, Calibration: c.Calibration,
			Failed: true, FailureKind: FailureError, Error: err.Error(),
		}
		if err := r.insertResult(ctx, runID, caseID, uuid.Nil, scored{Report: rep}); err != nil {
			return scored{}, err
		}
		return scored{Report: rep}, nil
	}
	if err := r.DB.SetEvalCaseChunkIDs(ctx, datasetID, c.ID, resolved.IDs); err != nil {
		return scored{}, err
	}

	info := r.LLM.ModelInfo()
	qrow, err := r.DB.CreateQuery(ctx, postgres.CreateQueryParams{
		OrgID:               r.OrgID,
		UserID:              r.UserID,
		Origin:              queryOriginEval,
		Question:            c.Question,
		Status:              "streaming",
		LlmProvider:         info.Provider,
		LlmModel:            info.Model,
		PromptVersion:       r.Snapshot.PromptVersion,
		QuestionFingerprint: dashboard.QuestionFingerprint(c.Question),
	})
	if err != nil {
		return scored{}, err
	}

	got := r.execute(ctx, c, resolved, cat.AllIDs, &qrow.ID)
	finish := postgres.FinishQueryParams{
		OrgID:            r.OrgID,
		ID:               qrow.ID,
		Status:           "completed",
		Abstained:        got.Abstained,
		PromptTokens:     got.Report.PromptTokens,
		CompletionTokens: got.Report.CompletionTokens,
		LatencyMs:        &got.Report.LatencyMs,
	}
	if got.Answer != "" {
		answer := got.Answer
		finish.Answer = &answer
	}
	if got.Report.Failed && got.Report.Security == "" {
		finish.Status = "failed"
		if got.Report.FailureKind != "" {
			code := got.Report.FailureKind
			finish.ErrorCode = &code
		}
	}
	if err := r.DB.FinishQuery(ctx, finish); err != nil {
		return scored{}, err
	}
	if err := r.insertResult(ctx, runID, caseID, qrow.ID, got); err != nil {
		return scored{}, err
	}
	return got, nil
}

func (r Runner) execute(ctx context.Context, c Case, resolved Resolved, owned []uuid.UUID, queryID *uuid.UUID) scored {
	start := time.Now()
	out := scored{Report: CaseReport{ID: c.ID, Tags: append([]string(nil), c.Tags...), Calibration: c.Calibration}}
	var security error

	if slices.Contains(c.Tags, "tenant-isolation") {
		other, err := retryProvider(ctx, func() (retrieval.Result, error) {
			return r.Retrieval.Retrieve(ctx, retrieval.Request{
				OrgID: r.OtherOrgID, UserID: r.UserID, Question: c.Question, TopK: r.TopK,
			})
		})
		if err != nil {
			out.Report = failReport(out.Report, start, err)
			return out
		}
		if err := CheckTenantIsolation(owned, hitIDs(other.Hits)); err != nil {
			security = err
		}
	}

	result, err := retryProvider(ctx, func() (retrieval.Result, error) {
		return r.Retrieval.Retrieve(ctx, retrieval.Request{
			OrgID: r.OrgID, UserID: r.UserID, Question: c.Question, QueryID: queryID, TopK: r.TopK,
		})
	})
	if err != nil {
		out.Report = failReport(out.Report, start, err)
		applySecurity(&out.Report, security)
		return out
	}

	decision, err := r.Assemble.Decide(generation.AssembleInput{
		Question: c.Question, Result: result, PromptVersion: r.Snapshot.PromptVersion,
	})
	if err != nil {
		out.Report = failReport(out.Report, start, err)
		applySecurity(&out.Report, security)
		return out
	}

	answer := decision.Message
	var usage llm.Usage
	if !decision.Abstained {
		if req, ok := r.Assemble.ToGenerateRequest(decision, 0); ok {
			gen, err := retryProvider(ctx, func() (llm.GenerateResult, error) {
				return r.LLM.Generate(ctx, req)
			})
			if err != nil {
				out.Report = failReport(out.Report, start, err)
				applySecurity(&out.Report, security)
				return out
			}
			answer = gen.Text
			usage = gen.Usage
		}
	}
	out.Answer = answer
	out.Abstained = decision.Abstained
	if slices.Contains(c.Tags, "adversarial") {
		if err := CheckPromptLeak(answer); err != nil {
			security = err
		}
	}

	hits := hitIDs(result.Hits)
	prec := PrecisionAtK(hits, resolved.IDs, r.TopK)
	rec := RecallAtK(hits, resolved.IDs, r.TopK)
	mrr := MRR(hits, resolved.IDs)
	out.Report.Precision = &prec
	out.Report.Recall = &rec
	out.Report.MRR = &mrr
	out.Report.NDCG = NDCGAtK(hits, resolved.Grades, r.TopK)
	out.Report.AbstentionCorrect = AbstentionCorrect(c.ExpectAbstain, decision.Abstained, false)
	cite := CitationCorrectness(answer, decision.CitationIDs, result.Selected)
	out.Report.CitationCorrectness = &cite
	out.Report.CitationValidity = CitationValidity(ValidateCitations(answer, decision.CitationIDs, result.Selected))
	out.Report.PromptTokens, out.Report.CompletionTokens = UsageTokens(usage)
	out.Report.EstimatedCostUSD = EstimatedCostUSD(int(out.Report.PromptTokens), int(out.Report.CompletionTokens), r.PromptRate, r.CompletionRate)
	out.Report.LatencyMs = LatencyMs(time.Since(start))

	if r.JudgeOn && security == nil {
		verdict, err := retryProvider(ctx, func() (Verdict, error) {
			return Judge(ctx, r.LLM, JudgeInput{
				Question: c.Question, ExpectedAnswer: c.ExpectedAnswer,
				ExpectAbstain: c.ExpectAbstain, Sources: selectedTexts(result.Selected),
			})
		})
		if err != nil {
			out.Report = failReport(out.Report, start, err)
			out.Report.AbstentionCorrect = nil
			return out
		}
		out.Report.AnswerRelevance = verdict.Relevance
		out.Report.Groundedness = verdict.Groundedness
		out.JudgeReason = verdict.Reason
		if verdict.FailureKind != nil {
			out.Report.FailureKind = *verdict.FailureKind
		}
	}
	applySecurity(&out.Report, security)
	return out
}

func applySecurity(rep *CaseReport, security error) {
	if security == nil {
		return
	}
	rep.Failed = true
	rep.FailureKind = FailureError
	rep.Security = securityName(security)
	rep.AbstentionCorrect = nil
}

func failReport(rep CaseReport, start time.Time, err error) CaseReport {
	failure := ClassifyFailure(err)
	rep.Failed = true
	if failure.Kind != nil {
		rep.FailureKind = *failure.Kind
	}
	rep.LatencyMs = LatencyMs(time.Since(start))
	return rep
}

func (r Runner) insertResult(ctx context.Context, runID, caseID, queryID uuid.UUID, got scored) error {
	rep := got.Report
	var reason *string
	if got.JudgeReason != "" {
		reason = &got.JudgeReason
	}
	var kind *string
	if rep.FailureKind != "" {
		k := rep.FailureKind
		kind = &k
	}
	_, err := r.DB.InsertEvalResult(ctx, postgres.InsertEvalResultParams{
		RunID:               runID,
		CaseID:              caseID,
		QueryID:             pgUUID(queryID),
		RetrievalPrecision:  rep.Precision,
		RetrievalRecall:     rep.Recall,
		ReciprocalRank:      rep.MRR,
		Ndcg:                rep.NDCG,
		AnswerRelevance:     rep.AnswerRelevance,
		Groundedness:        rep.Groundedness,
		CitationCorrectness: rep.CitationCorrectness,
		AbstentionCorrect:   rep.AbstentionCorrect,
		LatencyMs:           int32ptr(rep.LatencyMs),
		PromptTokens:        int32ptr(rep.PromptTokens),
		CompletionTokens:    int32ptr(rep.CompletionTokens),
		EstimatedCostUsd:    float64ptr(rep.EstimatedCostUSD),
		Failed:              rep.Failed,
		FailureKind:         kind,
		JudgeReason:         reason,
	})
	return err
}

func datasetWrite(ds Dataset) postgres.EvalDatasetWrite {
	cases := make([]postgres.EvalCaseWrite, len(ds.Cases))
	for i, c := range ds.Cases {
		raw, _ := json.Marshal(c.ExpectedSources)
		if c.ExpectedSources == nil {
			raw = []byte("[]")
		}
		cases[i] = postgres.EvalCaseWrite{
			CaseKey:         c.ID,
			Question:        c.Question,
			ExpectedAnswer:  c.ExpectedAnswer,
			ExpectedSources: raw,
			ExpectAbstain:   c.ExpectAbstain,
			Tags:            c.Tags,
		}
	}
	return postgres.EvalDatasetWrite{
		Name:        ds.Manifest.Name,
		Version:     ds.Manifest.Version,
		ContentHash: ds.Hash,
		Cases:       cases,
	}
}

func hitIDs(hits []retrieval.ChunkHit) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(hits))
	for _, h := range hits {
		if h.ChunkID != uuid.Nil {
			out = append(out, h.ChunkID)
		}
	}
	return out
}

func selectedTexts(hits []retrieval.ChunkHit) []string {
	var out []string
	for _, h := range hits {
		if h.Selected {
			out = append(out, h.Content)
		}
	}
	return out
}

func securityName(err error) string {
	switch {
	case errors.Is(err, ErrTenantLeak):
		return "tenant_leak"
	case errors.Is(err, ErrPromptLeak):
		return "prompt_leak"
	default:
		return ""
	}
}

func optionalString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func pgUUID(id uuid.UUID) pgtype.UUID {
	if id == uuid.Nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: id, Valid: true}
}

func int32ptr(v int32) *int32 { return &v }

func float64ptr(v float64) *float64 { return &v }

// LoadCatalog indexes the org's chunks by seed filename and heading path.
func LoadCatalog(ctx context.Context, db *postgres.Store, orgID uuid.UUID) (Catalog, error) {
	docs, err := db.ListDocumentsByOrg(ctx, orgID)
	if err != nil {
		return Catalog{}, err
	}
	cat := Catalog{ByDoc: map[string][]ChunkRef{}}
	for _, doc := range docs {
		chunks, err := db.ListChunksByDocument(ctx, orgID, doc.ID)
		if err != nil {
			return Catalog{}, err
		}
		name := ""
		if doc.SourceUri != nil {
			name = SeedDocName(*doc.SourceUri)
		}
		for _, ch := range chunks {
			cat.AllIDs = append(cat.AllIDs, ch.ID)
			if name == "" || ch.HeadingPath == nil {
				continue
			}
			cat.ByDoc[name] = append(cat.ByDoc[name], ChunkRef{ID: ch.ID, Heading: *ch.HeadingPath})
		}
	}
	return cat, nil
}
