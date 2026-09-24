package retrieval

import (
	"github.com/suveshmoza/ragdesk/backend/internal/ingestion"
)

// SelectContext marks Selected on ranked hits under chunk-count and token budgets.
//
// Walk order is the input order (final ranks from ApplyRerank). For each hit:
//  1. Skip for selection if minVectorScore > 0 and VectorScore < minVectorScore
//     (hit stays in the list with Selected=false).
//  2. Stop when maxChunks selected hits are reached.
//  3. Stop when adding the next hit would exceed tokenBudget — except the first
//     selected hit is always allowed even if it alone exceeds the budget
//     (avoids empty context on one oversized chunk).
//
// Token counts use ingestion.CountTokens on Content. Returns a copy; input is
// not mutated. Empty input → nil.
func SelectContext(hits []ChunkHit, maxChunks, tokenBudget int, minVectorScore float64) []ChunkHit {
	if len(hits) == 0 {
		return nil
	}
	out := make([]ChunkHit, len(hits))
	copy(out, hits)
	for i := range out {
		out[i].Selected = false
	}
	if maxChunks <= 0 || tokenBudget <= 0 {
		return out
	}

	selected := 0
	tokens := 0
	for i := range out {
		if selected >= maxChunks {
			break
		}
		if minVectorScore > 0 && out[i].VectorScore < minVectorScore {
			continue
		}
		t := ingestion.CountTokens(out[i].Content)
		if tokens+t > tokenBudget && selected > 0 {
			break
		}
		out[i].Selected = true
		selected++
		tokens += t
	}
	return out
}

// SelectedHits returns hits with Selected==true, preserving order.
func SelectedHits(hits []ChunkHit) []ChunkHit {
	out := make([]ChunkHit, 0, len(hits))
	for _, h := range hits {
		if h.Selected {
			out = append(out, h)
		}
	}
	return out
}
