package exercise

import "testing"

func TestTwoSum(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		wantI  int
		wantJ  int
		wantOK bool
	}{
		{"basic", []int{2, 7, 11, 15}, 9, 0, 1, true},
		{"later pair", []int{3, 2, 4}, 6, 1, 2, true},
		{"duplicates", []int{3, 3}, 6, 0, 1, true},
		{"no pair", []int{1, 2}, 10, -1, -1, false},
		{"nil", nil, 0, -1, -1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i, j, ok := TwoSum(tt.nums, tt.target)
			if i != tt.wantI || j != tt.wantJ || ok != tt.wantOK {
				t.Errorf("TwoSum(%v, %d) = (%d, %d, %v), want (%d, %d, %v)",
					tt.nums, tt.target, i, j, ok, tt.wantI, tt.wantJ, tt.wantOK)
			}
		})
	}
}
