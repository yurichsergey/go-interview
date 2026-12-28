package exercise

import "testing"

func TestFindKthLargest(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		k    int
		want int
	}{
		{"classic", []int{3, 2, 1, 5, 6, 4}, 2, 5},
		{"duplicates count", []int{3, 2, 3, 1, 2, 4, 5, 5, 6}, 4, 4},
		{"largest", []int{7, 1, 9}, 1, 9},
		{"smallest", []int{7, 1, 9}, 3, 1},
		{"single", []int{42}, 1, 42},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FindKthLargest(tt.nums, tt.k); got != tt.want {
				t.Errorf("FindKthLargest(%v, %d) = %d, want %d", tt.nums, tt.k, got, tt.want)
			}
		})
	}
}
