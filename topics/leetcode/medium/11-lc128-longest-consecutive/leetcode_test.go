package exercise

import "testing"

func TestLongestConsecutive(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{"classic", []int{100, 4, 200, 1, 3, 2}, 4},
		{"long run with duplicates", []int{0, 3, 7, 2, 5, 8, 4, 6, 0, 1}, 9},
		{"duplicates only", []int{1, 1, 1}, 1},
		{"negatives", []int{-2, -1, 0, 5}, 3},
		{"empty", nil, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LongestConsecutive(tt.nums); got != tt.want {
				t.Errorf("LongestConsecutive(%v) = %d, want %d", tt.nums, got, tt.want)
			}
		})
	}
}
