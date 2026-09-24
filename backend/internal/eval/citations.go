// Package eval holds offline evaluation scoring helpers.
//
// The full runner (cmd/eval, datasets, judges) lands in a later phase.
// Phase 7.4 ships the deterministic citation_correctness metric so the
// harness and API can share one definition.
package eval

import (
	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/generation"
	"github.com/suveshmoza/ragdesk/backend/internal/retrieval"
)

// CitationCorrectness scores structural citation validity for eval_results.
//
// allowed is the selected context chunk ID set (Decision.CitationIDs).
// selected is optional and only needed when callers also want TrustedSources;
// correctness itself depends only on answer markers vs allowed.
func CitationCorrectness(answer string, allowed []uuid.UUID, selected []retrieval.ChunkHit) float64 {
	return generation.ValidateCitations(answer, allowed, selected).Correctness
}

// ValidateCitations is a thin alias for generation.ValidateCitations so eval
// callers have a single import for metric computation.
func ValidateCitations(answer string, allowed []uuid.UUID, selected []retrieval.ChunkHit) generation.CitationReport {
	return generation.ValidateCitations(answer, allowed, selected)
}
