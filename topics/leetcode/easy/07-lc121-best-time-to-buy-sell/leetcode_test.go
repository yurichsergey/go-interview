package exercise

import "testing"

func TestMaxProfit(t *testing.T) {
	tests := []struct {
		name   string
		prices []int
		want   int
	}{
		{"classic", []int{7, 1, 5, 3, 6, 4}, 5},
		{"always falling", []int{7, 6, 4, 3, 1}, 0},
		{"two days up", []int{1, 2}, 1},
		{"single day", []int{5}, 0},
		{"empty", nil, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MaxProfit(tt.prices); got != tt.want {
				t.Errorf("MaxProfit(%v) = %d, want %d", tt.prices, got, tt.want)
			}
		})
	}
}
