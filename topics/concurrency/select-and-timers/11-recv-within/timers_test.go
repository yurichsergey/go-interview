package exercise

import (
	"testing"
	"time"
)

func TestRecvWithinValue(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 9
	v, ok := RecvWithin(ch, time.Second)
	if !ok || v != 9 {
		t.Errorf("RecvWithin() = %d, %v; want 9, true", v, ok)
	}
}

func TestRecvWithinTimeout(t *testing.T) {
	ch := make(chan int)
	start := time.Now()
	v, ok := RecvWithin(ch, 10*time.Millisecond)
	if ok || v != 0 {
		t.Errorf("RecvWithin() with nothing sent = %d, %v; want 0, false", v, ok)
	}
	if time.Since(start) < 5*time.Millisecond {
		t.Error("RecvWithin returned before the timeout")
	}
}

func TestRecvWithinClosed(t *testing.T) {
	ch := make(chan int)
	close(ch)
	v, ok := RecvWithin(ch, time.Second)
	if ok || v != 0 {
		t.Errorf("RecvWithin() on closed channel = %d, %v; want 0, false", v, ok)
	}
}
