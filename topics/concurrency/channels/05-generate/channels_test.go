package exercise

import (
	"slices"
	"testing"
	"time"
)

// drain reads ch until it is closed and returns the values. If ch is not
// closed within a second, it reports an error and returns what it has.
func drain(t *testing.T, ch <-chan int) []int {
	t.Helper()
	var out []int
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

func TestGenerate(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want []int
	}{
		{"zero", 0, nil},
		{"negative", -3, nil},
		{"one", 1, []int{0}},
		{"five", 5, []int{0, 1, 2, 3, 4}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := drain(t, Generate(tt.n)); !slices.Equal(got, tt.want) {
				t.Errorf("Generate(%d) sent %v, want %v", tt.n, got, tt.want)
			}
		})
	}
}
