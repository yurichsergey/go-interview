package exercise

import (
	"slices"
	"testing"
)

// closedWith returns a closed channel that holds vals.
func closedWith(vals ...int) chan int {
	ch := make(chan int, len(vals))
	for _, v := range vals {
		ch <- v
	}
	close(ch)
	return ch
}

func TestFirstN(t *testing.T) {
	tests := []struct {
		name string
		vals []int
		n    int
		want []int
	}{
		{"fewer than available", []int{1, 2, 3, 4, 5}, 2, []int{1, 2}},
		{"all available", []int{1, 2}, 10, []int{1, 2}},
		{"empty", nil, 3, nil},
		{"zero", []int{1, 2}, 0, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ch := closedWith(tt.vals...)
			if got := FirstN(ch, tt.n); !slices.Equal(got, tt.want) {
				t.Errorf("FirstN(n=%d) = %v, want %v", tt.n, got, tt.want)
			}
		})
	}

	t.Run("does not read past n", func(t *testing.T) {
		ch := closedWith(1, 2, 3, 4, 5)
		FirstN(ch, 2)
		// Three values must still be waiting in the buffer.
		if got := len(ch); got != 3 {
			t.Errorf("after FirstN(2), %d values are left, want 3", got)
		}
	})
}
