package seed

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveDocsDirPrefersDocs(t *testing.T) {
	root := t.TempDir()
	docs := filepath.Join(root, "docs")
	if err := os.MkdirAll(docs, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := resolveDocsDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if got != docs {
		t.Fatalf("got %q want %q", got, docs)
	}
}

func TestListMarkdown(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "a.md"), []byte("# A\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "b.txt"), []byte("plain\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "c.json"), []byte("{}"), 0o644)
	paths, err := listMarkdown(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 {
		t.Fatalf("got %d paths: %v", len(paths), paths)
	}
}

func TestTitleFromContent(t *testing.T) {
	if got := titleFromContent("# Billing\n\nHi", "x.md"); got != "Billing" {
		t.Fatalf("got %q", got)
	}
	if got := titleFromContent("no heading", "password-reset.md"); got != "password-reset" {
		t.Fatalf("got %q", got)
	}
}
