package exercise

import "testing"

func TestAtomicCount(t *testing.T) {
	tests := []struct {
		n, workers int
	}{
		{0, 4},
		{1000, 1},
		{10000, 8},
		{500, 0},
	}
	for _, tt := range tests {
		if got := AtomicCount(tt.n, tt.workers); got != int64(tt.n) {
			t.Errorf("AtomicCount(%d, %d) = %d, want %d", tt.n, tt.workers, got, tt.n)
		}
	}
}
