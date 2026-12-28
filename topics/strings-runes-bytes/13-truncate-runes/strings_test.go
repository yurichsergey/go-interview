package exercise

import "testing"

func TestTruncate(t *testing.T) {
	tests := []struct {
		in   string
		n    int
		want string
	}{
		{"", 3, ""},
		{"abc", 0, ""},
		{"abc", -2, ""},
		{"abc", 10, "abc"},
		{"abc", 3, "abc"},
		{"héllo", 2, "hé"},
		{"日本語", 1, "日"},
		{"日本語", 2, "日本"},
	}
	for _, tt := range tests {
		if got := Truncate(tt.in, tt.n); got != tt.want {
			t.Errorf("Truncate(%q, %d) = %q, want %q", tt.in, tt.n, got, tt.want)
		}
	}
}
