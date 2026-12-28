package exercise

import "testing"

func TestRepeat(t *testing.T) {
	tests := []struct {
		s    string
		n    int
		want string
	}{
		{"ab", 3, "ababab"},
		{"x", 1, "x"},
		{"x", 0, ""},
		{"go", -1, ""},
		{"", 5, ""},
		{"é", 2, "éé"},
	}
	for _, tt := range tests {
		if got := Repeat(tt.s, tt.n); got != tt.want {
			t.Errorf("Repeat(%q, %d) = %q, want %q", tt.s, tt.n, got, tt.want)
		}
	}
}
