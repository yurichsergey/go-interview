package exercise

import "testing"

// A table test lists the cases in one place. Each row is a name, the inputs and the
// expected result, so adding a case is one line.
func TestClamp(t *testing.T) {
	tests := []struct {
		name      string
		x, lo, hi int
		want      int
	}{
		{"inside the range", 5, 0, 10, 5},
		{"at the low edge", 0, 0, 10, 0},
		{"at the high edge", 10, 0, 10, 10},
		{"below the range", -3, 0, 10, 0},
		{"above the range", 42, 0, 10, 10},
		{"single value range", 7, 7, 7, 7},
	}
	for _, tt := range tests {
		got := Clamp(tt.x, tt.lo, tt.hi)
		if got != tt.want {
			t.Errorf("%s: Clamp(%d, %d, %d) = %d, want %d", tt.name, tt.x, tt.lo, tt.hi, got, tt.want)
		}
	}
}
