package exercise

import (
	"sync"
	"testing"
)

func TestCounterStartsAtZero(t *testing.T) {
	var c Counter
	if got := c.Value(); got != 0 {
		t.Errorf("Value() = %d, want 0", got)
	}
}

func TestCounterIncrements(t *testing.T) {
	var c Counter
	c.Inc()
	c.Inc()
	c.Inc()
	if got := c.Value(); got != 3 {
		t.Errorf("Value() after 3 Inc = %d, want 3", got)
	}
}

func TestCounterConcurrentIncrements(t *testing.T) {
	const goroutines = 50
	const incs = 100
	var c Counter

	var wg sync.WaitGroup
	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range incs {
				c.Inc()
			}
		}()
	}
	wg.Wait()

	if got := c.Value(); got != goroutines*incs {
		t.Errorf("Value() = %d, want %d", got, goroutines*incs)
	}
}
