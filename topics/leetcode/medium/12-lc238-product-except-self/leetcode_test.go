package exercise

import (
	"slices"
	"testing"
)

func TestProductExceptSelf(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want []int
	}{
		{"classic", []int{1, 2, 3, 4}, []int{24, 12, 8, 6}},
		{"with zeros", []int{-1, 1, 0, -3, 3}, []int{0, 0, 9, 0, 0}},
		{"two", []int{2, 3}, []int{3, 2}},
		{"single", []int{7}, []int{1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ProductExceptSelf(tt.nums); !slices.Equal(got, tt.want) {
				t.Errorf("ProductExceptSelf(%v) = %v, want %v", tt.nums, got, tt.want)
			}
		})
	}
}
