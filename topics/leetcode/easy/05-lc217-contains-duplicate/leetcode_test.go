package exercise

import "testing"

func TestContainsDuplicate(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want bool
	}{
		{"repeat", []int{1, 2, 3, 1}, true},
		{"all distinct", []int{1, 2, 3, 4}, false},
		{"single", []int{1}, false},
		{"empty", nil, false},
		{"zeros", []int{0, 0}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ContainsDuplicate(tt.nums); got != tt.want {
				t.Errorf("ContainsDuplicate(%v) = %v, want %v", tt.nums, got, tt.want)
			}
		})
	}
}
