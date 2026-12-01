package ingestion_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/ingestion"
)

func TestNormalizeTrimsAndCollapsesBlanks(t *testing.T) {
	in := "line  \t\n\n\n\nnext\n\n\n"
	got, err := ingestion.Normalize(in)
	if err != nil {
		t.Fatal(err)
	}
	if got != "line\n\n\nnext" {
		t.Fatalf("got %q", got)
	}
}

func TestNormalizePreservesListIndent(t *testing.T) {
	in := "  - item one\n  - item two\n"
	got, err := ingestion.Normalize(in)
	if err != nil {
		t.Fatal(err)
	}
	if got != "  - item one\n  - item two" {
		t.Fatalf("got %q", got)
	}
}

func TestNormalizeEmpty(t *testing.T) {
	_, err := ingestion.Normalize("  \n\n\t")
	if !errors.Is(err, ingestion.ErrEmptyContent) {
		t.Fatalf("got %v", err)
	}
}

func TestCanonicalForHashUsesNormalize(t *testing.T) {
	got, err := ingestion.CanonicalForHash([]byte("\xEF\xBB\xBFhello  \r\n\r\n\r\nworld"))
	if err != nil {
		t.Fatal(err)
	}
	if got != "hello\n\n\nworld" {
		t.Fatalf("got %q", got)
	}
}

func TestCountTokensDeterministic(t *testing.T) {
	a := ingestion.CountTokens("Hello, world!")
	b := ingestion.CountTokens("Hello, world!")
	if a != b || a < 3 {
		t.Fatalf("tokens=%d", a)
	}
}

func TestChunkNestedHeadings(t *testing.T) {
	doc := `# Billing

Intro.

## Refunds

Refund policy text.

## Invoices

Invoice notes.
`
	canonical, err := ingestion.Normalize(doc)
	if err != nil {
		t.Fatal(err)
	}
	chunks, err := ingestion.Chunk(canonical, ingestion.DefaultChunkConfig())
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) < 3 {
		t.Fatalf("expected ≥3 chunks, got %d: %+v", len(chunks), chunks)
	}
	foundRefunds := false
	for _, c := range chunks {
		if c.HeadingPath == "Billing > Refunds" {
			foundRefunds = true
			if !strings.Contains(c.Content, "Refund policy") {
				t.Fatalf("refund chunk content: %q", c.Content)
			}
		}
	}
	if !foundRefunds {
		t.Fatalf("missing refunds path: %+v", chunks)
	}
}

func TestChunkLongParagraphSplits(t *testing.T) {
	words := make([]string, 0, 900)
	for i := 0; i < 900; i++ {
		words = append(words, "word")
	}
	body := strings.Join(words, " ")
	cfg := ingestion.ChunkConfig{Version: "heading-v1", TargetTokens: 100, MaxTokens: 150, OverlapTokens: 10}
	chunks, err := ingestion.Chunk(body, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) < 5 {
		t.Fatalf("expected many chunks, got %d", len(chunks))
	}
	for _, c := range chunks {
		if c.TokenCount > cfg.MaxTokens+5 { // small slack for join artifacts
			t.Fatalf("chunk %d tokens=%d > max", c.Index, c.TokenCount)
		}
	}
}

func TestChunkFencedCodeNotSplitMidFence(t *testing.T) {
	doc := "# Code\n\nBefore.\n\n```go\nfunc main() {\n\tfmt.Println(\"hi\")\n}\n```\n\nAfter.\n"
	canonical, err := ingestion.Normalize(doc)
	if err != nil {
		t.Fatal(err)
	}
	cfg := ingestion.ChunkConfig{Version: "heading-v1", TargetTokens: 20, MaxTokens: 40, OverlapTokens: 5}
	chunks, err := ingestion.Chunk(canonical, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range chunks {
		opens := strings.Count(c.Content, "```")
		if opens == 1 {
			t.Fatalf("chunk %d splits mid-fence: %q", c.Index, c.Content)
		}
	}
}

func TestChunkUnicode(t *testing.T) {
	doc := "# 日本語\n\nこんにちは世界。café résumé.\n"
	canonical, err := ingestion.Normalize(doc)
	if err != nil {
		t.Fatal(err)
	}
	chunks, err := ingestion.Chunk(canonical, ingestion.DefaultChunkConfig())
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) != 1 {
		t.Fatalf("got %d chunks", len(chunks))
	}
	if chunks[0].HeadingPath != "日本語" {
		t.Fatalf("path %q", chunks[0].HeadingPath)
	}
	if !strings.Contains(chunks[0].Content, "こんにちは") {
		t.Fatalf("content %q", chunks[0].Content)
	}
}

func TestChunkEmptyErrors(t *testing.T) {
	_, err := ingestion.Chunk("   ", ingestion.DefaultChunkConfig())
	if !errors.Is(err, ingestion.ErrEmptyContent) {
		t.Fatalf("got %v", err)
	}
}

func TestChunkDeterministicStability(t *testing.T) {
	doc := readTestdata(t, "nested_headings.md")
	canonical, err := ingestion.Normalize(doc)
	if err != nil {
		t.Fatal(err)
	}
	cfg := ingestion.DefaultChunkConfig()
	a, err := ingestion.Chunk(canonical, cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := ingestion.Chunk(canonical, cfg)
	if err != nil {
		t.Fatal(err)
	}
	aj, _ := json.Marshal(a)
	bj, _ := json.Marshal(b)
	if string(aj) != string(bj) {
		t.Fatalf("unstable chunking\n%s\nvs\n%s", aj, bj)
	}
}

func TestChunkGoldens(t *testing.T) {
	cases := []string{"nested_headings", "fenced_code", "unicode"}
	cfg := ingestion.DefaultChunkConfig()
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			raw := readTestdata(t, name+".md")
			canonical, err := ingestion.Normalize(raw)
			if err != nil {
				t.Fatal(err)
			}
			chunks, err := ingestion.Chunk(canonical, cfg)
			if err != nil {
				t.Fatal(err)
			}
			got, err := json.Marshal(simplify(chunks), jsontext.WithIndent("  "))
			if err != nil {
				t.Fatal(err)
			}
			goldenPath := filepath.Join("testdata", name+".chunks.json")
			want, err := os.ReadFile(goldenPath)
			if err != nil {
				if os.IsNotExist(err) {
					if err := os.WriteFile(goldenPath, append(got, '\n'), 0o644); err != nil {
						t.Fatal(err)
					}
					t.Fatalf("wrote golden %s; re-run test", goldenPath)
				}
				t.Fatal(err)
			}
			if string(got)+"\n" != string(want) && string(got) != strings.TrimSuffix(string(want), "\n") {
				// Allow exact match with or without trailing newline
				if strings.TrimSpace(string(got)) != strings.TrimSpace(string(want)) {
					t.Fatalf("golden mismatch for %s\ngot:\n%s\nwant:\n%s", name, got, want)
				}
			}
		})
	}
}

func TestVectorID(t *testing.T) {
	org := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	doc := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	got := ingestion.VectorID(org, doc, 3, 7)
	want := "11111111-1111-1111-1111-111111111111/22222222-2222-2222-2222-222222222222/3/7"
	if got != want {
		t.Fatalf("got %q", got)
	}
}

func TestMergeTinySiblingsSameParent(t *testing.T) {
	doc := `# Parent

## Section

### A

tiny a

### B

tiny b

### C

` + strings.Repeat("word ", 200)
	canonical, err := ingestion.Normalize(doc)
	if err != nil {
		t.Fatal(err)
	}
	cfg := ingestion.ChunkConfig{Version: "heading-v1", TargetTokens: 512, MaxTokens: 768, OverlapTokens: 50}
	chunks, err := ingestion.Chunk(canonical, cfg)
	if err != nil {
		t.Fatal(err)
	}
	// A and B should merge under Parent > Section; C stays separate due to size.
	foundMerged := false
	for _, c := range chunks {
		if c.HeadingPath == "Parent > Section" && strings.Contains(c.Content, "tiny a") && strings.Contains(c.Content, "tiny b") {
			foundMerged = true
		}
	}
	if !foundMerged {
		t.Fatalf("expected merged A+B under Parent > Section, chunks=%+v", chunks)
	}
}

type goldenChunk struct {
	Index       int    `json:"index"`
	HeadingPath string `json:"heading_path"`
	Content     string `json:"content"`
	TokenCount  int    `json:"token_count"`
	ContentHash string `json:"content_hash"`
}

func simplify(chunks []ingestion.ChunkSpec) []goldenChunk {
	out := make([]goldenChunk, len(chunks))
	for i, c := range chunks {
		out[i] = goldenChunk{
			Index:       c.Index,
			HeadingPath: c.HeadingPath,
			Content:     c.Content,
			TokenCount:  c.TokenCount,
			ContentHash: c.ContentHash,
		}
	}
	return out
}

func readTestdata(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
