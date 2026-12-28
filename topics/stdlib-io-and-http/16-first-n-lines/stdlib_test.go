package exercise

import (
	"slices"
	"strings"
	"testing"
)

func TestFirstN(t *testing.T) {
	tests := []struct {
		name string
		in   string
		n    int
		want []string
	}{
		{"two of three", "a\nb\nc\n", 2, []string{"a", "b"}},
		{"more than available", "a\nb", 10, []string{"a", "b"}},
		{"no final newline", "x\ny", 2, []string{"x", "y"}},
		{"zero", "a\nb", 0, nil},
		{"negative", "a\nb", -1, nil},
		{"empty input", "", 3, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := FirstN(strings.NewReader(tt.in), tt.n)
			if err != nil || !slices.Equal(got, tt.want) {
				t.Errorf("FirstN(%q, %d) = %q, %v; want %q, nil", tt.in, tt.n, got, err, tt.want)
			}
		})
	}
}
