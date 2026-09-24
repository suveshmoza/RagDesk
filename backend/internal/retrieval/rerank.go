package retrieval

import (
	"slices"
	"strings"
	"unicode"
)

// ApplyRerank assigns final ranks to hydrated hits.
//
// When enabled is false: order is preserved (vector order), RerankScore is nil,
// Rank is 1..n.
//
// When enabled is true: each hit gets
//
//	rerank = wVec*vector_score + (1-wVec)*lexical
//
// Lexical score (deterministic, documented for tests):
//  1. Lowercase question, content, and heading_path.
//  2. Split on Unicode whitespace / punctuation / symbols into word tokens
//     (punctuation-only tokens dropped — same split spirit as ingestion.CountTokens).
//  3. contentOverlap = |qTokens ∩ contentTokens| / max(1, |qTokens|)
//  4. headingOverlap = |qTokens ∩ headingTokens| / max(1, |qTokens|)
//  5. lexical = min(1, contentOverlap + 0.25*headingOverlap)
//
// Hits are stable-sorted by rerank desc, then vector_score desc, then chunk UUID
// string ascending. RerankScore is set; Rank is reassigned 1..n.
//
// vectorWeight should be in [0,1] (validated by config); values outside are clamped.
func ApplyRerank(hits []ChunkHit, question string, enabled bool, vectorWeight float64) []ChunkHit {
	if len(hits) == 0 {
		return nil
	}
	out := make([]ChunkHit, len(hits))
	copy(out, hits)

	if !enabled {
		for i := range out {
			out[i].RerankScore = nil
			out[i].Rank = i + 1
		}
		return out
	}

	wVec := vectorWeight
	if wVec < 0 {
		wVec = 0
	}
	if wVec > 1 {
		wVec = 1
	}
	wLex := 1 - wVec
	qToks := tokenSet(question)

	scores := make([]float64, len(out))
	for i := range out {
		lex := lexicalScore(qToks, out[i].Content, out[i].HeadingPath)
		scores[i] = wVec*out[i].VectorScore + wLex*lex
		out[i].RerankScore = &scores[i]
	}

	slices.SortStableFunc(out, func(a, b ChunkHit) int {
		ra, rb := 0.0, 0.0
		if a.RerankScore != nil {
			ra = *a.RerankScore
		}
		if b.RerankScore != nil {
			rb = *b.RerankScore
		}
		if ra != rb {
			if ra > rb {
				return -1
			}
			return 1
		}
		if a.VectorScore != b.VectorScore {
			if a.VectorScore > b.VectorScore {
				return -1
			}
			return 1
		}
		return strings.Compare(a.ChunkID.String(), b.ChunkID.String())
	})

	for i := range out {
		out[i].Rank = i + 1
	}
	return out
}

func lexicalScore(qTokens map[string]struct{}, content, heading string) float64 {
	if len(qTokens) == 0 {
		return 0
	}
	contentOverlap := overlapRatio(qTokens, tokenSet(content))
	headingOverlap := overlapRatio(qTokens, tokenSet(heading))
	lex := contentOverlap + 0.25*headingOverlap
	if lex > 1 {
		return 1
	}
	return lex
}

func overlapRatio(q, other map[string]struct{}) float64 {
	if len(q) == 0 {
		return 0
	}
	n := 0
	for t := range q {
		if _, ok := other[t]; ok {
			n++
		}
	}
	return float64(n) / float64(len(q))
}

func tokenSet(s string) map[string]struct{} {
	s = strings.ToLower(s)
	out := make(map[string]struct{})
	var b strings.Builder
	flush := func() {
		if b.Len() == 0 {
			return
		}
		out[b.String()] = struct{}{}
		b.Reset()
	}
	for _, r := range s {
		switch {
		case unicode.IsSpace(r), unicode.IsPunct(r), unicode.IsSymbol(r):
			flush()
		default:
			b.WriteRune(r)
		}
	}
	flush()
	return out
}
