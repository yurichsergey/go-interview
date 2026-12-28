package exercise

import "testing"

func TestMaxArea(t *testing.T) {
	tests := []struct {
		name   string
		height []int
		want   int
	}{
		{"classic", []int{1, 8, 6, 2, 5, 4, 8, 3, 7}, 49},
		{"two lines", []int{1, 1}, 1},
		{"ends are tallest", []int{4, 3, 2, 1, 4}, 16},
		{"middle is tallest", []int{1, 2, 1}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MaxArea(tt.height); got != tt.want {
				t.Errorf("MaxArea(%v) = %d, want %d", tt.height, got, tt.want)
			}
		})
	}
}
