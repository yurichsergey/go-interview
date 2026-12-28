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

func TestFanIn(t *testing.T) {
	t.Run("no inputs", func(t *testing.T) {
		if got := drain(t, FanIn()); len(got) != 0 {
			t.Errorf("FanIn() sent %v, want nothing", got)
		}
	})

	t.Run("merges every value", func(t *testing.T) {
		got := drain(t, FanIn(closedWith(1, 2), closedWith(), closedWith(10, 20, 30)))
		// The order is not defined, so compare sorted values.
		slices.Sort(got)
		want := []int{1, 2, 10, 20, 30}
		if !slices.Equal(got, want) {
			t.Errorf("FanIn() sent %v, want %v in any order", got, want)
		}
	})
}
