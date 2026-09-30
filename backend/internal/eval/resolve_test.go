package eval_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/eval"
)

func TestResolveCase(t *testing.T) {
	id := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	cat := eval.Catalog{
		ByDoc: map[string][]eval.ChunkRef{
			"billing-and-refunds.md": {{ID: id, Heading: "Billing and refunds > Refunds"}},
		},
		AllIDs: []uuid.UUID{id},
	}
	got, err := eval.ResolveCase(cat, eval.Case{
		ID:   "billing-refund-window",
		Tags: []string{"answerable", "topic:billing"},
		ExpectedSources: []eval.Source{{
			Doc: "billing-and-refunds.md", HeadingPath: "Billing and refunds > Refunds",
		}},
	})
	if err != nil || len(got.IDs) != 1 || got.IDs[0] != id || got.Grades[id] != 1 {
		t.Fatalf("got %+v err %v", got, err)
	}
	if eval.SeedDocName("seed://billing-and-refunds.md") != "billing-and-refunds.md" {
		t.Fatal("seed uri")
	}

	_, err = eval.ResolveCase(cat, eval.Case{
		ID: "missing", Tags: []string{"answerable", "topic:billing"},
		ExpectedSources: []eval.Source{{Doc: "missing.md", HeadingPath: "H"}},
	})
	if err == nil {
		t.Fatal("expected missing doc")
	}
}

func TestAggregateSkipsFailedQuality(t *testing.T) {
	one := 1.0
	zero := 0.0
	ok := true
	rep := eval.BuildReport("run", eval.Snapshot{}, []eval.CaseReport{
		{ID: "ok", Tags: []string{"answerable"}, Precision: &one, Recall: &one, MRR: &one, AbstentionCorrect: &ok, CitationCorrectness: &one},
		{ID: "bad", Tags: []string{"answerable"}, Failed: true, Precision: &zero, Security: "tenant_leak"},
	})
	all := rep.Aggregates["all"]
	if all.Cases != 2 || all.Failed != 1 || all.FailureRate != 0.5 || all.TenantLeaks != 1 {
		t.Fatalf("%+v", all)
	}
	if all.Precision == nil || *all.Precision != 1 {
		t.Fatalf("precision %v", all.Precision)
	}
}
