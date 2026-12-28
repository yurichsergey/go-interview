package exercise

import (
	"testing"
	"time"
)

func TestRecvWithTimeout(t *testing.T) {
	t.Run("value ready", func(t *testing.T) {
		ch := make(chan int, 1)
		ch <- 42
		v, ok := RecvWithTimeout(ch, time.Second)
		if v != 42 || !ok {
			t.Errorf("RecvWithTimeout() = %d, %v; want 42, true", v, ok)
		}
	})

	t.Run("timeout", func(t *testing.T) {
		ch := make(chan int) // nothing is ever sent
		v, ok := RecvWithTimeout(ch, 10*time.Millisecond)
		if v != 0 || ok {
			t.Errorf("RecvWithTimeout() = %d, %v; want 0, false", v, ok)
		}
	})

	t.Run("closed channel", func(t *testing.T) {
		ch := make(chan int)
		close(ch)
		v, ok := RecvWithTimeout(ch, time.Second)
		if v != 0 || ok {
			t.Errorf("RecvWithTimeout(closed) = %d, %v; want 0, false", v, ok)
		}
	})
}
