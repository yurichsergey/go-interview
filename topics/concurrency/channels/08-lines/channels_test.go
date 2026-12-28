package exercise

import (
	"slices"
	"testing"
	"time"
)

// drainStrings reads ch until it is closed and returns the values. If ch is
// not closed within a second, it reports an error and returns what it has.
func drainStrings(t *testing.T, ch <-chan string) []string {
	t.Helper()
	var out []string
	timeout := time.After(time.Second)
	for {
		select {
		case v, ok := <-ch:
			if !ok {
				return out
			}
			out = append(out, v)
		case <-timeout:
			t.Errorf("channel was not closed within 1s")
			return out
		}
	}
}

func TestLines(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"empty", "", nil},
		{"one line", "a", []string{"a"}},
		{"two lines", "a\nb", []string{"a", "b"}},
		{"trailing newline", "a\nb\n", []string{"a", "b"}},
		{"empty line in the middle", "a\n\nb", []string{"a", "", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := drainStrings(t, Lines(tt.in)); !slices.Equal(got, tt.want) {
				t.Errorf("Lines(%q) sent %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
