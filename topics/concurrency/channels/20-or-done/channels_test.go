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

func TestOrDoneForwardsUntilInputCloses(t *testing.T) {
	done := make(chan struct{})
	defer close(done)

	got := drain(t, OrDone(done, closedWith(1, 2, 3)))
	if want := []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("OrDone() sent %v, want %v", got, want)
	}
}

func TestOrDoneStopsWhenDoneCloses(t *testing.T) {
	done := make(chan struct{})
	quit := make(chan struct{})
	defer close(quit)

	// An endless producer. It stops only when quit is closed.
	in := make(chan int)
	go func() {
		for i := 1; ; i++ {
			select {
			case in <- i:
			case <-quit:
				return
			}
		}
	}()

	out := OrDone(done, in)
	timeout := time.After(time.Second)
	for want := 1; want <= 3; want++ {
		select {
		case v := <-out:
			if v != want {
				t.Fatalf("received %d, want %d", v, want)
			}
		case <-timeout:
			t.Fatal("no value within 1s")
		}
	}

	close(done)
	// After done closes, out must close (values in flight may be dropped).
	drain(t, out)
}
