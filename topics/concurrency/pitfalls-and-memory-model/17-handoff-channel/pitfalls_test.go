package exercise

import "testing"

func TestHandoff(t *testing.T) {
	tests := []struct {
		in, want int
	}{
		{0, 0},
		{4, 8},
		{-3, -6},
		{1000, 2000},
	}
	for _, tt := range tests {
		if got := Handoff(tt.in); got != tt.want {
			t.Errorf("Handoff(%d) = %d, want %d", tt.in, got, tt.want)
		}
	}
}
