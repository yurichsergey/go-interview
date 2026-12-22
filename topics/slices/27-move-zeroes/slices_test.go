package exercise

import (
	"slices"
	"testing"
)

func TestMoveZeroes(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"nil", nil, nil},
		{"no zeros", []int{1, 2}, []int{1, 2}},
		{"all zeros", []int{0, 0}, []int{0, 0}},
		{"example", []int{0, 1, 0, 3, 12}, []int{1, 3, 12, 0, 0}},
		{"leading zeros", []int{0, 0, 1}, []int{1, 0, 0}},
		{"trailing zero", []int{4, 0}, []int{4, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			MoveZeroes(tt.in)
			if !slices.Equal(tt.in, tt.want) {
				t.Errorf("after MoveZeroes: got %v, want %v", tt.in, tt.want)
			}
		})
	}
}
