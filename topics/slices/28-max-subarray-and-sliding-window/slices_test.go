package exercise

import (
	"slices"
	"testing"
)

func TestMaxSubarray(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want int
	}{
		{"single", []int{5}, 5},
		{"all negative", []int{-3, -1, -2}, -1},
		{"mixed", []int{-2, 1, -3, 4, -1, 2, 1, -5, 4}, 6},
		{"all positive", []int{1, 2, 3}, 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MaxSubarray(tt.in); got != tt.want {
				t.Errorf("MaxSubarray(%v) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestMaxSlidingWindow(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		k    int
		want []int
	}{
		{"example", []int{1, 3, -1, -3, 5, 3, 6, 7}, 3, []int{3, 3, 5, 5, 6, 7}},
		{"window of one", []int{4, 2, 9}, 1, []int{4, 2, 9}},
		{"window is whole slice", []int{4, 2, 9}, 3, []int{9}},
		{"decreasing", []int{9, 7, 5, 3}, 2, []int{9, 7, 5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MaxSlidingWindow(tt.in, tt.k)
			if !slices.Equal(got, tt.want) {
				t.Errorf("MaxSlidingWindow(%v, %d) = %v, want %v", tt.in, tt.k, got, tt.want)
			}
		})
	}
}
