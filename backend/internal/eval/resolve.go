package eval

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/google/uuid"
)

// ChunkRef is one indexed chunk in the eval org.
type ChunkRef struct {
	ID      uuid.UUID
	Heading string
}

// Catalog maps seed filenames to their chunks. AllIDs is every chunk in the org.
type Catalog struct {
	ByDoc  map[string][]ChunkRef
	AllIDs []uuid.UUID
}

// SeedDocName returns the filename from a seed source URI such as seed://billing-and-refunds.md.
func SeedDocName(sourceURI string) string {
	name := strings.TrimPrefix(strings.TrimSpace(sourceURI), "seed://")
	name = strings.TrimPrefix(name, "seed:")
	return filepath.Base(filepath.ToSlash(name))
}

// Resolved is the chunk IDs for one case. Grades is nil for ungraded unanswerable cases.
type Resolved struct {
	IDs    []uuid.UUID
	Grades map[uuid.UUID]float64
}

// ResolveCase matches expected sources to chunk rows. A missing doc or heading fails the case.
func ResolveCase(cat Catalog, c Case) (Resolved, error) {
	ungraded := slices.Contains(c.Tags, "unanswerable")
	var ids []uuid.UUID
	var grades map[uuid.UUID]float64
	if !ungraded {
		grades = map[uuid.UUID]float64{}
	}
	seen := map[uuid.UUID]struct{}{}
	for _, src := range c.ExpectedSources {
		doc := SeedDocName(src.Doc)
		chunks := cat.ByDoc[doc]
		if len(chunks) == 0 {
			return Resolved{}, fmt.Errorf("case %s: doc %s not found", c.ID, src.Doc)
		}
		matched := false
		for _, ch := range chunks {
			if ch.Heading != src.HeadingPath {
				continue
			}
			matched = true
			if _, ok := seen[ch.ID]; ok {
				continue
			}
			seen[ch.ID] = struct{}{}
			ids = append(ids, ch.ID)
			if grades != nil {
				grades[ch.ID] = GradeValue(src)
			}
		}
		if !matched {
			return Resolved{}, fmt.Errorf("case %s: heading %q not found in %s", c.ID, src.HeadingPath, src.Doc)
		}
	}
	return Resolved{IDs: ids, Grades: grades}, nil
}
