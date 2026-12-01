package vecmath_test

import (
	"math"
	"testing"

	"github.com/suveshmoza/ragdesk/backend/internal/vecmath"
)

func TestL2Normalize(t *testing.T) {
	in := []float32{3, 4, 0}
	got := vecmath.L2Normalize(in)
	if math.Abs(float64(got[0])-0.6) > 1e-6 || math.Abs(float64(got[1])-0.8) > 1e-6 || got[2] != 0 {
		t.Fatalf("got %v", got)
	}
	if in[0] != 3 || in[1] != 4 {
		t.Fatalf("input mutated: %v", in)
	}
}

func TestL2NormalizeZeroAndEmpty(t *testing.T) {
	in := []float32{0, 0}
	got := vecmath.L2Normalize(in)
	if len(got) != 2 || got[0] != 0 || got[1] != 0 {
		t.Fatalf("got %v", got)
	}
	got[0] = 1
	if in[0] != 0 {
		t.Fatal("zero result aliases input")
	}
	if len(vecmath.L2Normalize(nil)) != 0 {
		t.Fatal("expected empty")
	}
}
