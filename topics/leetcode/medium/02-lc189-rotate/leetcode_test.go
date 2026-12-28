package exercise

import (
	"slices"
	"testing"
)

func TestRotate(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		k    int
		want []int
	}{
		{"nil", nil, 3, nil},
		{"k zero", []int{1, 2, 3}, 0, []int{1, 2, 3}},
		{"k two", []int{1, 2, 3, 4, 5}, 2, []int{4, 5, 1, 2, 3}},
		{"k equals len", []int{1, 2, 3}, 3, []int{1, 2, 3}},
		{"k larger than len", []int{1, 2, 3, 4, 5}, 7, []int{4, 5, 1, 2, 3}},
		{"one element", []int{9}, 4, []int{9}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			Rotate(tt.in, tt.k)
			if !slices.Equal(tt.in, tt.want) {
				t.Errorf("after Rotate(k=%d): got %v, want %v", tt.k, tt.in, tt.want)
			}
		})
	}
}
