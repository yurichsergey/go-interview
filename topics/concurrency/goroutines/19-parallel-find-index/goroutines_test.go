package exercise

import "testing"

func TestParallelFindIndex(t *testing.T) {
	negative := func(x int) bool { return x < 0 }

	// Negatives are at indexes 3, 5, 7 and 10.
	nums := []int{3, 1, 4, -1, 5, -9, 2, -6, 5, 3, -5}

	tests := []struct {
		name    string
		nums    []int
		workers int
		want    int
	}{
		{"empty", nil, 3, -1},
		{"no match", []int{1, 2, 3}, 2, -1},
		{"first element", []int{-1, 2}, 1, 0},
		{"last element", []int{1, 2, -3}, 3, 2},
		{"first match, one worker", nums, 1, 3},
		{"first match, several workers", nums, 4, 3},
		{"first match, many workers", nums, 8, 3},
		{"more workers than values", nums, 50, 3},
		{"only later chunks match", []int{1, 2, 3, 4, 5, -1, 7, 8, 9, -2}, 4, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParallelFindIndex(tt.nums, negative, tt.workers); got != tt.want {
				t.Errorf("ParallelFindIndex(%v, %d workers) = %d, want %d",
					tt.nums, tt.workers, got, tt.want)
			}
		})
	}
}
