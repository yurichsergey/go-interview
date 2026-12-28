package exercise

import (
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func TestWaitFlagReturnsAfterFlagIsSet(t *testing.T) {
	prev := runtime.GOMAXPROCS(1) // one P: the waiter must yield for the setter to run
	defer runtime.GOMAXPROCS(prev)

	var flag atomic.Bool
	go func() {
		time.Sleep(10 * time.Millisecond)
		flag.Store(true)
	}()

	done := make(chan struct{})
	go func() {
		WaitFlag(&flag)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("WaitFlag did not return within 2s")
	}
	if !flag.Load() {
		t.Error("WaitFlag returned before the flag was set")
	}
}

func TestWaitFlagReturnsAtOnceWhenSet(t *testing.T) {
	var flag atomic.Bool
	flag.Store(true)

	done := make(chan struct{})
	go func() {
		WaitFlag(&flag)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("WaitFlag did not return within 2s although the flag was already set")
	}
}
