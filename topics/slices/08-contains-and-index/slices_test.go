package exercise

import "testing"

func TestIndexOf(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		x    int
		want int
	}{
		{"nil", nil, 1, -1},
		{"missing", []int{1, 2, 3}, 9, -1},
		{"first", []int{4, 5, 6}, 4, 0},
		{"middle", []int{4, 5, 6}, 5, 1},
		{"last", []int{4, 5, 6}, 6, 2},
		{"duplicates return first", []int{7, 1, 7}, 7, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IndexOf(tt.in, tt.x); got != tt.want {
				t.Errorf("IndexOf(%v, %d) = %d, want %d", tt.in, tt.x, got, tt.want)
			}
		})
	}
}

func TestContains(t *testing.T) {
	if !Contains([]int{1, 2, 3}, 2) {
		t.Error("Contains([1 2 3], 2) = false, want true")
	}
	if Contains([]int{1, 2, 3}, 5) {
		t.Error("Contains([1 2 3], 5) = true, want false")
	}
	if Contains(nil, 0) {
		t.Error("Contains(nil, 0) = true, want false")
	}
}
