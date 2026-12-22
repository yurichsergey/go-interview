package exercise

import (
	"slices"
	"testing"
)

func TestInsertAt(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		i    int
		v    int
		want []int
	}{
		{"into nil", nil, 0, 5, []int{5}},
		{"at start", []int{2, 3}, 0, 1, []int{1, 2, 3}},
		{"in middle", []int{1, 3}, 1, 2, []int{1, 2, 3}},
		{"at end", []int{1, 2}, 2, 3, []int{1, 2, 3}},
		{"into full capacity", make([]int, 2), 1, 7, []int{0, 7, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := InsertAt(tt.in, tt.i, tt.v)
			if !slices.Equal(got, tt.want) {
				t.Errorf("InsertAt(%v, %d, %d) = %v, want %v", tt.in, tt.i, tt.v, got, tt.want)
			}
		})
	}
}
