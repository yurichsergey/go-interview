package exercise

import (
	"context"
	"testing"
)

func TestCountUntilDoneInputCloses(t *testing.T) {
	in := make(chan int, 3)
	in <- 1
	in <- 2
	in <- 3
	close(in)

	if got := CountUntilDone(context.Background(), in); got != 3 {
		t.Errorf("CountUntilDone() = %d, want 3", got)
	}
}

func TestCountUntilDoneCancelled(t *testing.T) {
	// The input stays open and empty, so only the cancel can stop the count.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	in := make(chan int)
	if got := CountUntilDone(ctx, in); got != 0 {
		t.Errorf("CountUntilDone(cancelled) = %d, want 0", got)
	}
}
