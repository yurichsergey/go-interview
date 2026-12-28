package exercise

import (
	"maps"
	"testing"
)

func TestRuneCounts(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want map[rune]int
	}{
		{"empty", "", map[rune]int{}},
		{"ascii", "aab", map[rune]int{'a': 2, 'b': 1}},
		{"accented", "héé", map[rune]int{'h': 1, 'é': 2}},
		{"cjk", "日日", map[rune]int{'日': 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RuneCounts(tt.in)
			if got == nil {
				t.Fatal("RuneCounts() = nil, want a non-nil map")
			}
			if !maps.Equal(got, tt.want) {
				t.Errorf("RuneCounts(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
