package exercise

import (
	"math"
	"testing"
)

// near reports whether two floats are within a small tolerance. Comparing floats
// with == after arithmetic can fail for values that should be equal.
func near(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestStats(t *testing.T) {
	tests := []struct {
		name                       string
		xs                         []float64
		wantMin, wantMax, wantMean float64
	}{
		{"one value", []float64{4}, 4, 4, 4},
		{"several", []float64{2, 8, 5}, 2, 8, 5},
		{"negatives", []float64{-3, -1, -2}, -3, -1, -2},
		{"fractions", []float64{0.5, 1.5}, 0.5, 1.5, 1},
		{"empty", nil, 0, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotMin, gotMax, gotMean := Stats(tt.xs)
			if !near(gotMin, tt.wantMin) || !near(gotMax, tt.wantMax) || !near(gotMean, tt.wantMean) {
				t.Errorf("Stats(%v) = %v, %v, %v; want %v, %v, %v",
					tt.xs, gotMin, gotMax, gotMean, tt.wantMin, tt.wantMax, tt.wantMean)
			}
		})
	}
}
