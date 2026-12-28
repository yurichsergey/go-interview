package exercise

import (
	"slices"
	"testing"
)

// t.Parallel lets subtests run at the same time, which speeds up slow test suites.
// Each subtest must not share mutable state with the others.
func TestSquares(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want []int
	}{
		{"four", 4, []int{0, 1, 4, 9}},
		{"one", 1, []int{0}},
		{"zero", 0, []int{}},
		{"negative", -2, []int{}},
		{"ten", 10, []int{0, 1, 4, 9, 16, 25, 36, 49, 64, 81}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := Squares(tt.n)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Squares(%d) = %v, want %v", tt.n, got, tt.want)
			}
		})
	}
}
