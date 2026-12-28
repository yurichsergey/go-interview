package exercise

import (
	"slices"
	"testing"
)

func TestChunk(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		n    int
		want [][]int
	}{
		{"nil", nil, 2, nil},
		{"even split", []int{1, 2, 3, 4}, 2, [][]int{{1, 2}, {3, 4}}},
		{"short last chunk", []int{1, 2, 3, 4, 5}, 2, [][]int{{1, 2}, {3, 4}, {5}}},
		{"chunk larger than slice", []int{1, 2}, 10, [][]int{{1, 2}}},
		{"chunk size one", []int{7, 8}, 1, [][]int{{7}, {8}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Chunk(tt.in, tt.n)
			if !slices.EqualFunc(got, tt.want, slices.Equal) {
				t.Errorf("Chunk(%v, %d) = %v, want %v", tt.in, tt.n, got, tt.want)
			}
		})
	}
}

func TestChunkCapacityIsLimited(t *testing.T) {
	got := Chunk([]int{1, 2, 3, 4}, 2)

	for i, c := range got {
		if cap(c) != len(c) {
			t.Errorf("chunk %d: cap = %d, want %d", i, cap(c), len(c))
		}
	}
}
