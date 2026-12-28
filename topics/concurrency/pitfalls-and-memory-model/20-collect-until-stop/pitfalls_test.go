package exercise

import (
	"slices"
	"testing"
	"time"
)

func TestCollectUntilClosed(t *testing.T) {
	in := make(chan int, 3)
	in <- 1
	in <- 2
	in <- 3
	close(in)
	stop := make(chan struct{})
	got := Collect(in, stop)
	if !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("Collect() = %v, want [1 2 3]", got)
	}
}

func TestCollectStoppedEarly(t *testing.T) {
	in := make(chan int, 1)
	in <- 5 // in is not closed, so only stop can end the loop
	stop := make(chan struct{})
	go func() {
		time.Sleep(10 * time.Millisecond) // long enough for the value to be read
		close(stop)
	}()
	got := Collect(in, stop)
	if !slices.Equal(got, []int{5}) {
		t.Errorf("Collect() = %v, want [5]", got)
	}
}

func TestCollectAlreadyStopped(t *testing.T) {
	in := make(chan int)
	stop := make(chan struct{})
	close(stop)
	if got := Collect(in, stop); len(got) != 0 {
		t.Errorf("Collect() with stop closed = %v, want empty", got)
	}
}
