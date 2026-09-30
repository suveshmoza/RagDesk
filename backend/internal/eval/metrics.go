package eval

import (
	"cmp"
	"math"
	"slices"

	"github.com/google/uuid"
)

// PrecisionAtK is the number of distinct relevant chunk IDs in the first k hits, divided by k.
// Hit order is the retrieval Hits order before the context cut. A repeated ID counts once.
// k larger than the hit list still divides by k. k below 1 returns 0.
func PrecisionAtK(hitIDs, relevant []uuid.UUID, k int) float64 {
	if k < 1 {
		return 0
	}
	return float64(relevantInTopK(hitIDs, relevant, k)) / float64(k)
}

// RecallAtK is the number of distinct relevant chunk IDs in the first k hits, divided by the
// number of distinct relevant IDs. Both empty returns 1. An empty relevant set with any hits
// returns 0. k below 1 considers no hits.
func RecallAtK(hitIDs, relevant []uuid.UUID, k int) float64 {
	rel := distinct(relevant)
	if len(rel) == 0 {
		if len(hitIDs) == 0 {
			return 1
		}
		return 0
	}
	return float64(relevantInTopK(hitIDs, relevant, k)) / float64(len(rel))
}

// MRR is 1 divided by the 1-based index of the first relevant hit, or 0 when none match.
func MRR(hitIDs, relevant []uuid.UUID) float64 {
	rel := idSet(relevant)
	for i, id := range hitIDs {
		if _, ok := rel[id]; ok {
			return 1 / float64(i+1)
		}
	}
	return 0
}

// NDCGAtK is normalized discounted cumulative gain over the first k hits.
// grades nil leaves the score unset (ungraded unanswerable cases).
// A non-nil map scores every ID in it; IDs absent from the map have gain 0.
// Binary cases pass grade 1 for each relevant ID. A repeated hit ID contributes
// gain only at its first position. Ideal gain uses each graded ID once.
// The score is 0 when k is below 1 or no grade is positive.
func NDCGAtK(hitIDs []uuid.UUID, grades map[uuid.UUID]float64, k int) *float64 {
	if grades == nil {
		return nil
	}
	score := 0.0
	if ideal := idealDCG(grades, k); k >= 1 && ideal > 0 {
		score = dcg(hitIDs, grades, k) / ideal
	}
	return &score
}

// BinaryGrades maps each relevant ID to grade 1. The map is non-nil, including when relevant is empty.
func BinaryGrades(relevant []uuid.UUID) map[uuid.UUID]float64 {
	out := make(map[uuid.UUID]float64, len(relevant))
	for _, id := range relevant {
		if _, ok := out[id]; !ok {
			out[id] = 1
		}
	}
	return out
}

func relevantInTopK(hitIDs, relevant []uuid.UUID, k int) int {
	if k < 1 || len(hitIDs) == 0 {
		return 0
	}
	rel := idSet(relevant)
	seen := make(map[uuid.UUID]struct{}, k)
	n := 0
	limit := min(k, len(hitIDs))
	for _, id := range hitIDs[:limit] {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		if _, ok := rel[id]; ok {
			n++
		}
	}
	return n
}

func distinct(ids []uuid.UUID) []uuid.UUID {
	if len(ids) == 0 {
		return nil
	}
	seen := make(map[uuid.UUID]struct{}, len(ids))
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func idSet(ids []uuid.UUID) map[uuid.UUID]struct{} {
	set := make(map[uuid.UUID]struct{}, len(ids))
	for _, id := range ids {
		set[id] = struct{}{}
	}
	return set
}

func dcg(hitIDs []uuid.UUID, grades map[uuid.UUID]float64, k int) float64 {
	seen := make(map[uuid.UUID]struct{}, k)
	limit := k
	if limit > len(hitIDs) {
		limit = len(hitIDs)
	}
	sum := 0.0
	for i, id := range hitIDs[:limit] {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		sum += gain(grades[id]) / math.Log2(float64(i+2))
	}
	return sum
}

func idealDCG(grades map[uuid.UUID]float64, k int) float64 {
	ranked := make([]float64, 0, len(grades))
	for _, grade := range grades {
		if grade > 0 {
			ranked = append(ranked, grade)
		}
	}
	slices.SortFunc(ranked, func(a, b float64) int { return cmp.Compare(b, a) })
	if k < len(ranked) {
		ranked = ranked[:k]
	}
	sum := 0.0
	for i, grade := range ranked {
		sum += gain(grade) / math.Log2(float64(i+2))
	}
	return sum
}

func gain(grade float64) float64 {
	if grade <= 0 || math.IsNaN(grade) {
		return 0
	}
	return math.Pow(2, grade) - 1
}
