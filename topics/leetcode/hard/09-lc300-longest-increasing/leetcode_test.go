package exercise

import "testing"

func TestLengthOfLIS(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{"classic", []int{10, 9, 2, 5, 3, 7, 101, 18}, 4},
		{"with zeros", []int{0, 1, 0, 3, 2, 3}, 4},
		{"all equal", []int{7, 7, 7}, 1},
		{"increasing", []int{1, 2, 3, 4}, 4},
		{"decreasing", []int{4, 3, 2, 1}, 1},
		{"empty", nil, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LengthOfLIS(tt.nums); got != tt.want {
				t.Errorf("LengthOfLIS(%v) = %d, want %d", tt.nums, got, tt.want)
			}
		})
	}
}
