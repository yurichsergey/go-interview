package exercise

import "testing"

func TestSearch(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		want   int
	}{
		{"middle", []int{-1, 0, 3, 5, 9, 12}, 9, 4},
		{"first", []int{-1, 0, 3, 5, 9, 12}, -1, 0},
		{"last", []int{-1, 0, 3, 5, 9, 12}, 12, 5},
		{"missing", []int{-1, 0, 3, 5, 9, 12}, 2, -1},
		{"too big", []int{-1, 0, 3, 5, 9, 12}, 100, -1},
		{"single hit", []int{5}, 5, 0},
		{"empty", nil, 5, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Search(tt.nums, tt.target); got != tt.want {
				t.Errorf("Search(%v, %d) = %d, want %d", tt.nums, tt.target, got, tt.want)
			}
		})
	}
}
