package httpapi

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
)

var citePattern = regexp.MustCompile(`\[cite:([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})\]`)

const citationSnippetRunes = 240

// extractCitationIDs returns unique UUIDs referenced as [cite:<uuid>] in text,
// preserving first-seen order. Invalid UUID strings are skipped.
func extractCitationIDs(text string) []uuid.UUID {
	matches := citePattern.FindAllStringSubmatch(text, -1)
	if len(matches) == 0 {
		return nil
	}
	seen := make(map[uuid.UUID]struct{}, len(matches))
	out := make([]uuid.UUID, 0, len(matches))
	for _, m := range matches {
		id, err := uuid.Parse(m[1])
		if err != nil {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func citationAllowed(id uuid.UUID, allowed map[uuid.UUID]struct{}) bool {
	_, ok := allowed[id]
	return ok
}

func citationPayload(hit retrieval.ChunkHit) map[string]any {
	return map[string]any{
		"chunk_id":     hit.ChunkID.String(),
		"document_id":  hit.DocumentID.String(),
		"title":        hit.DocumentTitle,
		"heading_path": hit.HeadingPath,
		"snippet":      snippetRunes(hit.Content, citationSnippetRunes),
	}
}

func snippetRunes(s string, max int) string {
	s = strings.TrimSpace(s)
	if max <= 0 || utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return string(runes[:max]) + "…"
}

func selectedByID(hits []retrieval.ChunkHit) map[uuid.UUID]retrieval.ChunkHit {
	out := make(map[uuid.UUID]retrieval.ChunkHit, len(hits))
	for _, h := range hits {
		out[h.ChunkID] = h
	}
	return out
}

func allowedCitationSet(ids []uuid.UUID) map[uuid.UUID]struct{} {
	out := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		out[id] = struct{}{}
	}
	return out
}
