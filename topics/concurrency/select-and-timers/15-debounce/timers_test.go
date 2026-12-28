package exercise

import (
	"testing"
	"time"
)

func TestDebounceKeepsLastOfBurst(t *testing.T) {
	in := make(chan int)
	out := Debounce(in, 50*time.Millisecond)

	go func() {
		in <- 1
		in <- 2
		in <- 3
		close(in)
	}()

	var got []int
	for v := range out {
		got = append(got, v)
	}
	if len(got) != 1 || got[0] != 3 {
		t.Errorf("Debounce output = %v, want [3]", got)
	}
}

func TestDebounceFlushesOnClose(t *testing.T) {
	in := make(chan int, 1)
	out := Debounce(in, time.Hour)
	in <- 8
	close(in)

	select {
	case v, ok := <-out:
		if !ok || v != 8 {
			t.Errorf("first output = %d, %v; want 8, true", v, ok)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Debounce did not flush the pending value when in was closed")
	}
	if _, ok := <-out; ok {
		t.Error("output was not closed after the flush")
	}
}
