package exercise

import (
	"strings"
	"testing"
)

func TestJoinComma(t *testing.T) {
	tests := []struct {
		name  string
		parts []string
		want  string
	}{
		{"none", nil, ""},
		{"one", []string{"a"}, "a"},
		{"three", []string{"a", "b", "c"}, "a, b, c"},
		{"empty pieces", []string{"", ""}, ", "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := JoinComma(tt.parts); got != tt.want {
				t.Errorf("JoinComma(%q) = %q, want %q", tt.parts, got, tt.want)
			}
		})
	}
}

// BenchmarkJoinComma measures the join. Run it with go test -bench JoinComma -benchmem.
// Only the benchmark is timed, so the setup goes before the loop.
func BenchmarkJoinComma(b *testing.B) {
	parts := strings.Split(strings.Repeat("word,", 100), ",")
	b.ReportAllocs()
	for range b.N {
		JoinComma(parts)
	}
}
