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

func TestProducerSendsAllValues(t *testing.T) {
	got := drain(t, Producer(context.Background(), 1, 2, 3))
	if want := []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("Producer() sent %v, want %v", got, want)
	}
}

func TestProducerNoValues(t *testing.T) {
	if got := drain(t, Producer(context.Background())); len(got) != 0 {
		t.Errorf("Producer() with no values sent %v", got)
	}
}

func TestProducerStopsWhenCancelled(t *testing.T) {
	// The values are many, and the reader stops after the first three. After
	// cancel, the producer must stop and close the channel. It must not deliver
	// all of the values.
	values := make([]int, 1000)
	for i := range values {
		values[i] = i
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	out := Producer(ctx, values...)
	timeout := time.After(time.Second)
	for range 3 {
		select {
		case <-out:
		case <-timeout:
			t.Fatal("no value within 1s")
		}
	}
	cancel()

	got := drain(t, out)
	if len(got) >= len(values)-3 {
		t.Errorf("after cancel, %d more values were sent; the producer did not stop", len(got))
	}
}
