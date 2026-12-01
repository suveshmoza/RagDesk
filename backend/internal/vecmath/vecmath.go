// Package vecmath holds small vector helpers shared by embedding clients and stores.
package vecmath

import "math"

// L2Normalize returns a unit-length copy of v. The input is not modified.
// A zero vector is returned as a zero copy.
func L2Normalize(v []float32) []float32 {
	out := make([]float32, len(v))
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	if sum == 0 {
		return out
	}
	inv := float32(1 / math.Sqrt(sum))
	for i, x := range v {
		out[i] = x * inv
	}
	return out
}
