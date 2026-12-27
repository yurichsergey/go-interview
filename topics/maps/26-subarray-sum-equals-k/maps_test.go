package exercise

import "testing"

func TestSubarraySumEquals(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		k    int
		want int
	}{
		{"nil", nil, 0, 0},
		{"empty", []int{}, 5, 0},
		{"no match", []int{1, 2}, 10, 0},
		{"ones", []int{1, 1, 1}, 2, 2},
		{"prefix match", []int{1, 2, 3}, 3, 2},
		{"all zeros", []int{0, 0, 0}, 0, 6},
		{"negatives", []int{1, -1, 1, -1}, 0, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SubarraySumEquals(tt.nums, tt.k); got != tt.want {
				t.Errorf("SubarraySumEquals(%v, %d) = %d, want %d", tt.nums, tt.k, got, tt.want)
			}
		})
	}
}
