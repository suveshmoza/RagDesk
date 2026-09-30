package eval_test

import (
	"math"
	"testing"

	"github.com/google/uuid"
	"github.com/suveshmoza/ragdesk/backend/internal/eval"
)

func TestRetrievalMetrics(t *testing.T) {
	a, b, c := id(1), id(2), id(3)

	tests := []struct {
		name      string
		hits      []uuid.UUID
		relevant  []uuid.UUID
		k         int
		precision float64
		recall    float64
		mrr       float64
	}{
		{
			name:      "both empty",
			k:         5,
			precision: 0,
			recall:    1,
			mrr:       0,
		},
		{
			name:      "empty hits with relevant",
			relevant:  []uuid.UUID{a},
			k:         5,
			precision: 0,
			recall:    0,
			mrr:       0,
		},
		{
			name:      "relevant empty but hits exist",
			hits:      []uuid.UUID{a},
			k:         1,
			precision: 0,
			recall:    0,
			mrr:       0,
		},
		{
			name:      "top two of three",
			hits:      []uuid.UUID{a, b, c},
			relevant:  []uuid.UUID{a, c},
			k:         2,
			precision: 0.5,
			recall:    0.5,
			mrr:       1,
		},
		{
			name:      "k larger than the list",
			hits:      []uuid.UUID{a},
			relevant:  []uuid.UUID{a},
			k:         4,
			precision: 0.25,
			recall:    1,
			mrr:       1,
		},
		{
			name:      "duplicate hit ids",
			hits:      []uuid.UUID{a, a, b},
			relevant:  []uuid.UUID{a, b},
			k:         3,
			precision: 2.0 / 3.0,
			recall:    1,
			mrr:       1,
		},
		{
			name:      "duplicate relevant ids",
			hits:      []uuid.UUID{a, b},
			relevant:  []uuid.UUID{a, a},
			k:         2,
			precision: 0.5,
			recall:    1,
			mrr:       1,
		},
		{
			name:      "first relevant at rank 3",
			hits:      []uuid.UUID{b, b, a},
			relevant:  []uuid.UUID{a},
			k:         3,
			precision: 1.0 / 3.0,
			recall:    1,
			mrr:       1.0 / 3.0,
		},
		{
			name:      "k below 1",
			hits:      []uuid.UUID{a},
			relevant:  []uuid.UUID{a},
			k:         0,
			precision: 0,
			recall:    0,
			mrr:       1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := eval.PrecisionAtK(tt.hits, tt.relevant, tt.k); !close(got, tt.precision) {
				t.Fatalf("precision %v", got)
			}
			if got := eval.RecallAtK(tt.hits, tt.relevant, tt.k); !close(got, tt.recall) {
				t.Fatalf("recall %v", got)
			}
			if got := eval.MRR(tt.hits, tt.relevant); !close(got, tt.mrr) {
				t.Fatalf("mrr %v", got)
			}
		})
	}
}

func TestNDCG(t *testing.T) {
	a, b := id(1), id(2)
	hits := []uuid.UUID{a, b}

	if eval.NDCGAtK(hits, nil, 2) != nil {
		t.Fatal("nil grades should leave nDCG unset")
	}

	binary := eval.BinaryGrades([]uuid.UUID{a, b})
	if got := eval.NDCGAtK(hits, binary, 2); got == nil || !close(*got, 1) {
		t.Fatalf("binary nDCG %v", got)
	}

	// Reversed binary: gain only at rank 2. DCG = 1/log2(3), IDCG = 1.
	reversed := eval.NDCGAtK([]uuid.UUID{b, a}, eval.BinaryGrades([]uuid.UUID{a}), 2)
	if reversed == nil || !close(*reversed, 0.6309297535714575) {
		t.Fatalf("reversed nDCG %v", reversed)
	}

	// Grades A=1 then B=3. DCG = 1 + 7/log2(3), IDCG = 7 + 1/log2(3).
	graded := eval.NDCGAtK(hits, map[uuid.UUID]float64{a: 1, b: 3}, 2)
	if graded == nil || !close(*graded, 0.7098097413968655) {
		t.Fatalf("graded nDCG %v", graded)
	}

	// The second A is the same chunk. Ideal gain still includes B once.
	// DCG = 7, IDCG = 7 + 1/log2(3).
	dup := eval.NDCGAtK([]uuid.UUID{a, a}, map[uuid.UUID]float64{a: 3, b: 1}, 2)
	if dup == nil || !close(*dup, 7/7.630929753571458) {
		t.Fatalf("duplicate nDCG %v", dup)
	}

	// One perfect hit and k past the list. Ideal also has only one document.
	wide := eval.NDCGAtK([]uuid.UUID{a}, eval.BinaryGrades([]uuid.UUID{a}), 5)
	if wide == nil || !close(*wide, 1) {
		t.Fatalf("wide k nDCG %v", wide)
	}

	emptyGrades := eval.BinaryGrades(nil)
	zero := eval.NDCGAtK([]uuid.UUID{a}, emptyGrades, 2)
	if zero == nil || *zero != 0 {
		t.Fatalf("no positive grades %v", zero)
	}
}

func TestGradeValueDefaultsToOne(t *testing.T) {
	if eval.GradeValue(eval.Source{Doc: "a.md", HeadingPath: "H"}) != 1 {
		t.Fatal("default grade")
	}
	zero := 0.0
	if eval.GradeValue(eval.Source{Grade: &zero}) != 0 {
		t.Fatal("explicit zero")
	}
	three := 3.0
	if eval.GradeValue(eval.Source{Grade: &three}) != 3 {
		t.Fatal("explicit grade")
	}
}

func id(n byte) uuid.UUID {
	var out uuid.UUID
	out[0] = n
	return out
}

func close(got, want float64) bool {
	return math.Abs(got-want) < 1e-12
}
