package eval_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/eval"
)

func TestLoadV1StableHash(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "seed-data", "eval", "v1")
	first, err := eval.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	second, err := eval.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if first.Hash == "" || first.Hash != second.Hash {
		t.Fatalf("hash %q vs %q", first.Hash, second.Hash)
	}
	if first.Manifest.Name != "seed" || first.Manifest.Version != "v1" {
		t.Fatalf("manifest %+v", first.Manifest)
	}
	if len(first.Cases) < 24 {
		t.Fatalf("cases %d", len(first.Cases))
	}
	if first.Cases[0].ID != "billing-refund-window" {
		t.Fatalf("file order %s", first.Cases[0].ID)
	}

	reordered := append([]eval.Case(nil), first.Cases...)
	reordered[0], reordered[len(reordered)-1] = reordered[len(reordered)-1], reordered[0]
	pretty := writeDataset(t, "v1", first.Manifest, reordered)
	again, err := eval.Load(pretty)
	if err != nil {
		t.Fatal(err)
	}
	if again.Hash != first.Hash {
		t.Fatalf("reorder changed hash")
	}
	if again.Cases[0].ID == first.Cases[0].ID {
		t.Fatalf("file order was sorted")
	}

	mutated := append([]eval.Case(nil), first.Cases...)
	q := mutated[0].Question + "?"
	mutated[0].Question = q
	changed := writeDataset(t, "v1", first.Manifest, mutated)
	loaded, err := eval.Load(changed)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Hash == first.Hash {
		t.Fatal("question edit kept the hash")
	}
}

func TestLoadRejectsInvalidCases(t *testing.T) {
	manifest := eval.Manifest{Name: "seed", Version: "v1", Notes: "n"}
	source := eval.Source{Doc: "billing-and-refunds.md", HeadingPath: "Billing and refunds > Refunds"}
	answer := "14 days"

	tests := []struct {
		name  string
		dir   string
		cases []eval.Case
		want  error
	}{
		{
			name: "duplicate id",
			dir:  "v1",
			cases: []eval.Case{
				answerable("same", &answer, source),
				answerable("same", &answer, source),
			},
			want: eval.ErrDuplicateCase,
		},
		{
			name:  "answerable without sources",
			dir:   "v1",
			cases: []eval.Case{answerable("a", &answer)},
			want:  eval.ErrAnswerableWithoutSources,
		},
		{
			name:  "answerable without expected answer",
			dir:   "v1",
			cases: []eval.Case{answerable("a", nil, source)},
			want:  eval.ErrMissingExpectedAnswer,
		},
		{
			name: "unanswerable with sources",
			dir:  "v1",
			cases: []eval.Case{{
				ID:              "u",
				Question:        "price?",
				Tags:            []string{"unanswerable", "topic:billing"},
				ExpectAbstain:   true,
				ExpectedSources: []eval.Source{source},
			}},
			want: eval.ErrUnanswerableWithSources,
		},
		{
			name: "unknown tag",
			dir:  "v1",
			cases: []eval.Case{{
				ID:       "t",
				Question: "q",
				Tags:     []string{"nonsense", "topic:billing"},
			}},
			want: eval.ErrInvalidTags,
		},
		{
			name: "topic only",
			dir:  "v1",
			cases: []eval.Case{{
				ID:       "t",
				Question: "q",
				Tags:     []string{"topic:billing"},
			}},
			want: eval.ErrInvalidTags,
		},
		{
			name: "version directory mismatch",
			dir:  "v2",
			cases: []eval.Case{
				answerable("a", &answer, source),
			},
			want: eval.ErrVersionMismatch,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := writeDataset(t, tt.dir, manifest, tt.cases)
			_, err := eval.Load(dir)
			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v", err)
			}
		})
	}

	t.Run("unknown field", func(t *testing.T) {
		dir := t.TempDir()
		versionDir := filepath.Join(dir, "v1")
		if err := os.Mkdir(versionDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(versionDir, "manifest.json"), []byte(`{"name":"seed","version":"v1","notes":""}`), 0o644); err != nil {
			t.Fatal(err)
		}
		body := `[{"id":"a","question":"q","tag":"answerable","tags":["answerable","topic:billing"],"expected_answer":"x","expect_abstain":false,"expected_sources":[{"doc":"d.md","heading_path":"H"}],"calibration":false,"notes":""}]`
		if err := os.WriteFile(filepath.Join(versionDir, "cases.json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := eval.Load(versionDir)
		if err == nil {
			t.Fatal("expected unknown field to fail")
		}
	})
}

func TestCompareHash(t *testing.T) {
	insert, err := eval.Compare("", "abc")
	if err != nil || !insert {
		t.Fatalf("insert=%v err=%v", insert, err)
	}
	insert, err = eval.Compare("abc", "abc")
	if err != nil || insert {
		t.Fatalf("noop insert=%v err=%v", insert, err)
	}
	_, err = eval.Compare("abc", "abd")
	if !errors.Is(err, eval.ErrDatasetChanged) {
		t.Fatalf("got %v", err)
	}
	_, err = eval.Compare("abc", "")
	if !errors.Is(err, eval.ErrEmptyHash) {
		t.Fatalf("got %v", err)
	}
}

func answerable(id string, answer *string, sources ...eval.Source) eval.Case {
	return eval.Case{
		ID:              id,
		Question:        "q",
		Tags:            []string{"answerable", "topic:billing"},
		ExpectedAnswer:  answer,
		ExpectedSources: sources,
	}
}

func writeDataset(t *testing.T, version string, manifest eval.Manifest, cases []eval.Case) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), version)
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeJSON(t, filepath.Join(dir, "manifest.json"), manifest)
	writeJSON(t, filepath.Join(dir, "cases.json"), cases)
	return dir
}

func writeJSON(t *testing.T, path string, v any) {
	t.Helper()
	raw, err := json.Marshal(v, jsontext.WithIndent("  "))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}
