package exercise

import (
	"reflect"
	"sync"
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

func TestTee(t *testing.T) {
	t.Run("both outputs get every value", func(t *testing.T) {
		a, b := Tee(closedWith(1, 2, 3))

		// Read both outputs at the same time, as the doc comment asks.
		var gotA, gotB []int
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			gotA = drain(t, a)
		}()
		go func() {
			defer wg.Done()
			gotB = drain(t, b)
		}()
		wg.Wait()

		want := []int{1, 2, 3}
		if !reflect.DeepEqual(gotA, want) {
			t.Errorf("first output = %v, want %v", gotA, want)
		}
		if !reflect.DeepEqual(gotB, want) {
			t.Errorf("second output = %v, want %v", gotB, want)
		}
	})

	t.Run("empty input closes both", func(t *testing.T) {
		a, b := Tee(closedWith())
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			drain(t, a)
		}()
		go func() {
			defer wg.Done()
			drain(t, b)
		}()
		wg.Wait()
	})
}
