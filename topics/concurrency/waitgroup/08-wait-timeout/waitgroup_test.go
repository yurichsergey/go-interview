package exercise

import (
	"sync"
	"testing"
	"time"
)

func TestWaitTimeout(t *testing.T) {
	t.Run("already finished", func(t *testing.T) {
		var wg sync.WaitGroup
		if !WaitTimeout(&wg, time.Second) {
			t.Error("WaitTimeout() = false for a zero counter, want true")
		}
	})

	t.Run("finishes in time", func(t *testing.T) {
		var wg sync.WaitGroup
		wg.Add(1)
		go wg.Done()
		if !WaitTimeout(&wg, time.Second) {
			t.Error("WaitTimeout() = false, want true")
		}
	})

	t.Run("times out", func(t *testing.T) {
		var wg sync.WaitGroup
		wg.Add(1)
		// The counter is not decremented until the end of the test, so the
		// wait must time out.
		defer wg.Done()
		if WaitTimeout(&wg, 20*time.Millisecond) {
			t.Error("WaitTimeout() = true, want false (the work never finished)")
		}
	})
}
