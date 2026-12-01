//go:build integration

package integration

import (
	"encoding/json/v2"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/store"
	"github.com/suveshmoza/ragdesk/backend/internal/store/postgres"
)

func TestEnsureEvalDatasetIsImmutable(t *testing.T) {
	s := openStore(t)
	c := ctx(t)
	org, _ := seedOrgAdmin(t, s, "eval-"+uuid.NewString()[:8])

	answer := "14 days"
	sources, err := json.Marshal([]map[string]string{{
		"doc":          "billing-and-refunds.md",
		"heading_path": "Billing and refunds > Refunds",
	}})
	if err != nil {
		t.Fatal(err)
	}
	ds := postgres.EvalDatasetWrite{
		Name:        "seed",
		Version:     "v1",
		ContentHash: "hash-one",
		Cases: []postgres.EvalCaseWrite{{
			CaseKey:         "billing-refund-window",
			Question:        "How many days do I have to request a refund?",
			Tags:            []string{"answerable", "topic:billing"},
			ExpectedAnswer:  &answer,
			ExpectedSources: sources,
		}},
	}

	first, err := s.EnsureEvalDataset(c, org.ID, ds)
	if err != nil {
		t.Fatalf("insert: %v", err)
	}
	if first.ContentHash != ds.ContentHash {
		t.Fatalf("hash %s", first.ContentHash)
	}

	again, err := s.EnsureEvalDataset(c, org.ID, ds)
	if err != nil {
		t.Fatalf("noop: %v", err)
	}
	if again.ID != first.ID {
		t.Fatal("dataset id changed")
	}
	cases, err := s.ListEvalCasesByDataset(c, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 1 || cases[0].CaseKey != "billing-refund-window" || cases[0].ExpectAbstain {
		t.Fatalf("cases %+v", cases)
	}
	if len(cases[0].ExpectedSources) == 0 || cases[0].ExpectedAnswer == nil {
		t.Fatalf("case fields %+v", cases[0])
	}

	changed := ds
	changed.ContentHash = "hash-two"
	_, err = s.EnsureEvalDataset(c, org.ID, changed)
	if !errors.Is(err, store.ErrDatasetChanged) {
		t.Fatalf("got %v", err)
	}
	stored, err := s.GetEvalDatasetByKey(c, org.ID, "seed", "v1")
	if err != nil {
		t.Fatal(err)
	}
	if stored.ContentHash != "hash-one" {
		t.Fatalf("hash overwritten: %s", stored.ContentHash)
	}

	run, err := s.InsertEvalRun(c, postgres.InsertEvalRunParams{DatasetID: first.ID})
	if err != nil {
		t.Fatal(err)
	}
	if run.Status != "running" {
		t.Fatalf("status %s", run.Status)
	}
	abstained := true
	result, err := s.InsertEvalResult(c, postgres.InsertEvalResultParams{
		RunID:             run.ID,
		CaseID:            cases[0].ID,
		AbstentionCorrect: &abstained,
		Failed:            false,
	})
	if err != nil {
		t.Fatal(err)
	}
	finished, err := s.FinishEvalRun(c, run.ID, "completed")
	if err != nil {
		t.Fatal(err)
	}
	if finished.Status != "completed" || !finished.CompletedAt.Valid {
		t.Fatalf("finished %+v", finished)
	}
	listed, err := s.ListEvalResultsByRun(c, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].CaseID != result.CaseID || listed[0].AbstentionCorrect == nil || !*listed[0].AbstentionCorrect {
		t.Fatalf("results %+v", listed)
	}
}
