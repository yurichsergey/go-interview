package exercise

import "testing"

func TestSum(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want int
	}{
		{"nil", nil, 0},
		{"empty", []int{}, 0},
		{"one", []int{5}, 5},
		{"many", []int{1, 2, 3, -4}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Sum(tt.in); got != tt.want {
				t.Errorf("Sum(%v) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestMax(t *testing.T) {
	got, ok := Max([]int{3, 9, -2, 7})
	if !ok || got != 9 {
		t.Errorf("Max = (%d, %v), want (9, true)", got, ok)
	}

	got, ok = Max([]int{-5, -1, -9})
	if !ok || got != -1 {
		t.Errorf("Max = (%d, %v), want (-1, true)", got, ok)
	}

	got, ok = Max(nil)
	if ok || got != 0 {
		t.Errorf("Max(nil) = (%d, %v), want (0, false)", got, ok)
	}
}
