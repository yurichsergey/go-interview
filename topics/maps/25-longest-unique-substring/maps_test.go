package exercise

import "testing"

func TestLongestUniqueSubstring(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want int
	}{
		{"empty", "", 0},
		{"one", "a", 1},
		{"all same", "bbbbb", 1},
		{"abc then repeat", "abcabcbb", 3},
		{"repeat in the middle", "pwwkew", 3},
		{"repeat not in window", "abba", 2},
		{"multi-byte runes", "日本語日本", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LongestUniqueSubstring(tt.in); got != tt.want {
				t.Errorf("LongestUniqueSubstring(%q) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}
