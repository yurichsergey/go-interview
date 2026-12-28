package exercise

import (
	"context"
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

func TestWorkerPoolProcessesAllJobs(t *testing.T) {
	square := func(x int) int { return x * x }

	for _, workers := range []int{1, 3, 8} {
		got := drain(t, WorkerPool(context.Background(), closedWith(1, 2, 3, 4, 5, 6), workers, square))
		// Order is not defined, so compare sorted values.
		slices.Sort(got)
		if want := []int{1, 4, 9, 16, 25, 36}; !slices.Equal(got, want) {
			t.Errorf("WorkerPool(%d workers) sent %v, want %v in any order", workers, got, want)
		}
	}
}

func TestWorkerPoolStopsWhenCancelled(t *testing.T) {
	// The jobs stay open, so the pool can only finish because of the cancel.
	ctx, cancel := context.WithCancel(context.Background())
	jobs := make(chan int)
	out := WorkerPool(ctx, jobs, 4, func(x int) int { return x })

	cancel()

	// The output must close after the cancel, even though jobs is still open.
	drain(t, out)
}
