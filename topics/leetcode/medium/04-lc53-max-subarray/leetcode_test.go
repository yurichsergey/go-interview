package exercise

import "testing"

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
