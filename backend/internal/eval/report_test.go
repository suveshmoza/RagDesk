package eval

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCompareBaselineNoPath(t *testing.T) {
	var buf bytes.Buffer
	if err := CompareBaseline(&buf, "", Report{}, false); err != nil {
		t.Fatal(err)
	}
	if got := buf.String(); got != "no baseline\n" {
		t.Fatalf("got %q", got)
	}
	if err := CompareBaseline(&buf, "", Report{}, true); err == nil {
		t.Fatal("strict without path should fail")
	}
}

func TestCompareBaselineStrictSecurityRegression(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "baseline.json")
	raw := `{
  "precision_at_k": 0.5,
  "recall_at_k": 0.5,
  "mrr": 0.5,
  "abstention_accuracy": 1,
  "citation_correctness": 1,
  "tenant_leaks": 0,
  "prompt_leaks": 0
}`
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	rep := Report{Aggregates: map[string]Aggregate{
		"all": {TenantLeaks: 1, PromptLeaks: 0, Precision: f64(0.5)},
	}}
	var buf bytes.Buffer
	err := CompareBaseline(&buf, path, rep, true)
	if !errors.Is(err, ErrBaselineRegression) {
		t.Fatalf("err=%v", err)
	}

	rep.Aggregates["all"] = Aggregate{TenantLeaks: 0, PromptLeaks: 0, Precision: f64(0.5)}
	if err := CompareBaseline(&buf, path, rep, true); err != nil {
		t.Fatal(err)
	}
}

func f64(v float64) *float64 { return &v }
