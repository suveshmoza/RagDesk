package ingestion

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrintSeedDocChunks(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "seed-data", "docs")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		canonical, err := Normalize(string(b))
		if err != nil {
			t.Fatal(err)
		}
		chunks, err := Chunk(canonical, DefaultChunkConfig())
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s (%d chunks)", e.Name(), len(chunks))
		for _, c := range chunks {
			t.Logf("  %3d tok  %s", c.TokenCount, c.HeadingPath)
		}
	}
}
