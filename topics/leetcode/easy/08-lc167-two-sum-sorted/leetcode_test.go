package exercise

import "testing"

func TestTwoSumSorted(t *testing.T) {
	tests := []struct {
		name         string
		numbers      []int
		target       int
		wantI, wantJ int
		wantOK       bool
	}{
		{"first and last", []int{2, 7, 11, 15}, 9, 0, 1, true},
		{"first and last again", []int{2, 3, 4}, 6, 0, 2, true},
		{"negatives", []int{-3, -1, 0, 4}, -4, 0, 1, true},
		{"no pair", []int{1, 2, 3}, 10, -1, -1, false},
		{"empty", nil, 1, -1, -1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i, j, ok := TwoSumSorted(tt.numbers, tt.target)
			if i != tt.wantI || j != tt.wantJ || ok != tt.wantOK {
				t.Errorf("TwoSumSorted(%v, %d) = %d, %d, %v; want %d, %d, %v",
					tt.numbers, tt.target, i, j, ok, tt.wantI, tt.wantJ, tt.wantOK)
			}
		})
	}
}
