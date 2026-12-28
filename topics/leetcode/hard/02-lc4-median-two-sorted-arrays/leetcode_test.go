package exercise

import "testing"

func TestFindMedianSortedArrays(t *testing.T) {
	tests := []struct {
		name         string
		nums1, nums2 []int
		want         float64
	}{
		{"odd total", []int{1, 3}, []int{2}, 2},
		{"even total", []int{1, 2}, []int{3, 4}, 2.5},
		{"one empty", nil, []int{1}, 1},
		{"zeros", []int{0, 0}, []int{0, 0}, 0},
		{"interleaved", []int{1, 5, 9}, []int{2, 3, 4, 6, 7}, 4.5},
		{"negatives", []int{-5, -1}, []int{-3}, -3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FindMedianSortedArrays(tt.nums1, tt.nums2); got != tt.want {
				t.Errorf("FindMedianSortedArrays(%v, %v) = %v, want %v", tt.nums1, tt.nums2, got, tt.want)
			}
		})
	}
}
