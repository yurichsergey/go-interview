package exercise

import (
	"slices"
	"testing"
)

func TestParallelSquares(t *testing.T) {
	got := ParallelSquares([]int{1, 2, 3, 4, 5})
	if !slices.Equal(got, []int{1, 4, 9, 16, 25}) {
		t.Errorf("ParallelSquares() = %v, want [1 4 9 16 25]", got)
	}
}

func TestParallelSquaresEmpty(t *testing.T) {
	if got := ParallelSquares(nil); len(got) != 0 {
		t.Errorf("ParallelSquares(nil) = %v, want empty", got)
	}
}
