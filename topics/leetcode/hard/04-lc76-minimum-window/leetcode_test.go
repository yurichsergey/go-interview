package exercise

import "testing"

func TestMinWindow(t *testing.T) {
	tests := []struct {
		name, s, t, want string
	}{
		{"classic", "ADOBECODEBANC", "ABC", "BANC"},
		{"exact", "a", "a", "a"},
		{"not enough", "a", "aa", ""},
		{"repeats needed", "aa", "aa", "aa"},
		{"first of equal windows", "ab", "b", "b"},
		{"missing letter", "ABC", "D", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MinWindow(tt.s, tt.t); got != tt.want {
				t.Errorf("MinWindow(%q, %q) = %q, want %q", tt.s, tt.t, got, tt.want)
			}
		})
	}
}
