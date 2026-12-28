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

func TestStage(t *testing.T) {
	times10 := func(v int) int { return v * 10 }

	for _, workers := range []int{1, 3, 8} {
		got := drain(t, Stage(closedWith(1, 2, 3, 4, 5, 6), workers, times10))
		// Order is not defined, so compare sorted values.
		slices.Sort(got)
		want := []int{10, 20, 30, 40, 50, 60}
		if !slices.Equal(got, want) {
			t.Errorf("Stage(%d workers) sent %v, want %v in any order", workers, got, want)
		}
	}

	t.Run("empty input closes the output", func(t *testing.T) {
		if got := drain(t, Stage(closedWith(), 3, times10)); len(got) != 0 {
			t.Errorf("Stage(empty) sent %v, want nothing", got)
		}
	})
}
