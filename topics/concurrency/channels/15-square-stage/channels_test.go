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

// closedWith returns a closed channel that holds vals.
func closedWith(vals ...int) <-chan int {
	ch := make(chan int, len(vals))
	for _, v := range vals {
		ch <- v
	}
	close(ch)
	return ch
}

func TestSquare(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"empty", nil, nil},
		{"positive", []int{1, 2, 3}, []int{1, 4, 9}},
		{"negative", []int{-4, 0}, []int{16, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := drain(t, Square(closedWith(tt.in...))); !slices.Equal(got, tt.want) {
				t.Errorf("Square(%v) sent %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}
