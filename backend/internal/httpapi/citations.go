package httpapi

import (
	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
)

// citationTracker incrementally validates [cite:…] markers against the selected
// allow-list and emits at most one SSE citation per valid chunk ID.
type citationTracker struct {
	allowed  []uuid.UUID
	selected []retrieval.ChunkHit
	emitted  map[uuid.UUID]struct{}
	last     generation.CitationReport
}

func newCitationTracker(allowed []uuid.UUID, selected []retrieval.ChunkHit) *citationTracker {
	return &citationTracker{
		allowed:  allowed,
		selected: selected,
		emitted:  make(map[uuid.UUID]struct{}),
	}
}

// Update re-validates the full answer so far and returns newly allowed sources
// that have not yet been emitted (fabricated IDs are discarded).
func (t *citationTracker) Update(answer string) []generation.TrustedSource {
	if t == nil {
		return nil
	}
	t.last = generation.ValidateCitations(answer, t.allowed, t.selected)
	var fresh []generation.TrustedSource
	for _, src := range t.last.Sources {
		if _, ok := t.emitted[src.ChunkID]; ok {
			continue
		}
		t.emitted[src.ChunkID] = struct{}{}
		fresh = append(fresh, src)
	}
	return fresh
}

func (t *citationTracker) Report() generation.CitationReport {
	if t == nil {
		return generation.CitationReport{Correctness: 1}
	}
	return t.last
}
