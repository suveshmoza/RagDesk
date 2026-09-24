package generation

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
)

// Cite marker format locked by grounded-v1 system prompt: [cite:{chunk_uuid}].
var (
	citeUUIDPattern  = regexp.MustCompile(`\[cite:([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})\]`)
	citeLoosePattern = regexp.MustCompile(`\[cite:([^\]]*)\]`)
)

const DefaultSnippetRunes = 240

// TrustedSource is citation metadata hydrated only from selected retrieval hits
// (Postgres-backed fields), never from model-produced titles/URLs.
type TrustedSource struct {
	ChunkID     uuid.UUID
	DocumentID  uuid.UUID
	Title       string
	HeadingPath string
	Snippet     string
}

// CitationReport is the result of validating model-emitted [cite:…] markers
// against the selected context allow-list (Decision.CitationIDs).
type CitationReport struct {
	// Parsed is unique well-formed chunk UUIDs found in the answer (first-seen order).
	Parsed []uuid.UUID
	// Valid is Parsed ∩ allowed (first-seen order).
	Valid []uuid.UUID
	// Invalid is Parsed \ allowed (first-seen order). These must never become SSE sources.
	Invalid []uuid.UUID
	// Malformed is the count of [cite:…] markers whose body is not a UUID.
	Malformed int
	// Sources are trusted payloads for Valid IDs present in selected hits.
	Sources []TrustedSource
	// Correctness is ValidUnique / ParsedUnique when ParsedUnique > 0.
	// When ParsedUnique == 0: 1.0 if Malformed == 0, else 0.0.
	// This is a deterministic structural score for eval.citation_correctness —
	// not a judge of answer quality.
	Correctness float64
}

// ParseCiteIDs returns unique well-formed [cite:<uuid>] IDs in first-seen order.
func ParseCiteIDs(text string) []uuid.UUID {
	matches := citeUUIDPattern.FindAllStringSubmatch(text, -1)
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

// CountMalformedCites counts [cite:…] markers that are not well-formed UUIDs.
func CountMalformedCites(text string) int {
	n := 0
	for _, m := range citeLoosePattern.FindAllStringSubmatch(text, -1) {
		if _, err := uuid.Parse(strings.TrimSpace(m[1])); err != nil {
			n++
		}
	}
	return n
}

// ValidateCitations parses answer cite markers, discards IDs outside allowed,
// and hydrates trusted sources from selected hits only.
//
// allowed should be Decision.CitationIDs (selected chunk IDs). selected supplies
// title/heading/snippet; IDs in Valid but missing from selected are omitted from
// Sources (still counted Valid for Correctness against the allow-list).
func ValidateCitations(answer string, allowed []uuid.UUID, selected []retrieval.ChunkHit) CitationReport {
	allow := make(map[uuid.UUID]struct{}, len(allowed))
	for _, id := range allowed {
		allow[id] = struct{}{}
	}
	byID := make(map[uuid.UUID]retrieval.ChunkHit, len(selected))
	for _, h := range selected {
		byID[h.ChunkID] = h
	}

	parsed := ParseCiteIDs(answer)
	malformed := CountMalformedCites(answer)

	var valid, invalid []uuid.UUID
	var sources []TrustedSource
	for _, id := range parsed {
		if _, ok := allow[id]; !ok {
			invalid = append(invalid, id)
			continue
		}
		valid = append(valid, id)
		if h, ok := byID[id]; ok {
			sources = append(sources, TrustedSourceFromHit(h, DefaultSnippetRunes))
		}
	}

	return CitationReport{
		Parsed:      parsed,
		Valid:       valid,
		Invalid:     invalid,
		Malformed:   malformed,
		Sources:     sources,
		Correctness: CitationCorrectness(len(valid), len(parsed), malformed),
	}
}

// CitationCorrectness computes the structural citation score used for
// eval_results.citation_correctness.
func CitationCorrectness(validUnique, parsedUnique, malformed int) float64 {
	if parsedUnique > 0 {
		return float64(validUnique) / float64(parsedUnique)
	}
	if malformed > 0 {
		return 0
	}
	return 1
}

// TrustedSourceFromHit builds a TrustedSource from a retrieval hit.
func TrustedSourceFromHit(h retrieval.ChunkHit, snippetRunes int) TrustedSource {
	if snippetRunes <= 0 {
		snippetRunes = DefaultSnippetRunes
	}
	return TrustedSource{
		ChunkID:     h.ChunkID,
		DocumentID:  h.DocumentID,
		Title:       h.DocumentTitle,
		HeadingPath: h.HeadingPath,
		Snippet:     SnippetRunes(h.Content, snippetRunes),
	}
}

// SnippetRunes trims and truncates trusted chunk content for citation cards.
func SnippetRunes(s string, max int) string {
	s = strings.TrimSpace(s)
	if max <= 0 || utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return string(runes[:max]) + "…"
}

// SSEPayload maps a TrustedSource to the OpenAPI citation event fields.
func (s TrustedSource) SSEPayload() map[string]any {
	return map[string]any{
		"chunk_id":     s.ChunkID.String(),
		"document_id":  s.DocumentID.String(),
		"title":        s.Title,
		"heading_path": s.HeadingPath,
		"snippet":      s.Snippet,
	}
}
