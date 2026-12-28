package exercise

import "testing"

func TestParallelSum(t *testing.T) {
	xs := make([]int, 1000)
	for i := range xs {
		xs[i] = i + 1
	}
	tests := []struct {
		name  string
		parts int
	}{
		{"one part", 1},
		{"three parts", 3},
		{"more parts than values", 2000},
		{"zero is one part", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParallelSum(xs, tt.parts); got != 500500 {
				t.Errorf("ParallelSum(1..1000, %d) = %d, want 500500", tt.parts, got)
			}
		})
	}
}

func TestParallelSumEmpty(t *testing.T) {
	if got := ParallelSum(nil, 4); got != 0 {
		t.Errorf("ParallelSum(nil) = %d, want 0", got)
	}
}
