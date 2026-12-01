package query

import (
	"strings"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
)

// citationTracker emits each allowed citation once as the answer grows.
type citationTracker struct {
	allowed  []uuid.UUID
	selected []retrieval.ChunkHit
	emitted  map[uuid.UUID]struct{}
	buf      strings.Builder
	last     generation.CitationReport
}

func newCitationTracker(allowed []uuid.UUID, selected []retrieval.ChunkHit) *citationTracker {
	return &citationTracker{
		allowed:  allowed,
		selected: selected,
		emitted:  make(map[uuid.UUID]struct{}),
	}
}

// Feed appends delta and returns newly valid, not-yet-emitted sources.
func (t *citationTracker) Feed(delta string) []generation.TrustedSource {
	if t == nil {
		return nil
	}
	if delta != "" {
		t.buf.WriteString(delta)
	}
	return t.scanFresh()
}

// Update rescans the full answer string (batch / final flush).
func (t *citationTracker) Update(answer string) []generation.TrustedSource {
	if t == nil {
		return nil
	}
	t.buf.Reset()
	t.buf.WriteString(answer)
	return t.scanFresh()
}

func (t *citationTracker) scanFresh() []generation.TrustedSource {
	t.last = generation.ValidateCitations(t.buf.String(), t.allowed, t.selected)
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
