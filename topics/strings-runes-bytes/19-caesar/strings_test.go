package exercise

import "testing"

func TestCaesar(t *testing.T) {
	tests := []struct {
		in    string
		shift int
		want  string
	}{
		{"", 3, ""},
		{"abc", 1, "bcd"},
		{"xyz", 3, "abc"},
		{"Hello, World!", 13, "Uryyb, Jbeyq!"},
		{"abc", -1, "zab"},
		{"abc", 27, "bcd"},
		{"abc", 0, "abc"},
		{"héllo", 1, "iémmp"},
	}
	for _, tt := range tests {
		if got := Caesar(tt.in, tt.shift); got != tt.want {
			t.Errorf("Caesar(%q, %d) = %q, want %q", tt.in, tt.shift, got, tt.want)
		}
	}
}
