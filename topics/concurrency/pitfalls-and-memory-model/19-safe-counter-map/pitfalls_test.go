package exercise

import (
	"sync"
	"testing"
)

func TestCounterZeroValue(t *testing.T) {
	var c Counter
	if got := c.Get("x"); got != 0 {
		t.Errorf("Get(x) on a new counter = %d, want 0", got)
	}
	c.Inc("x")
	c.Inc("x")
	c.Inc("y")
	if got := c.Get("x"); got != 2 {
		t.Errorf("Get(x) = %d, want 2", got)
	}
	if got := c.Get("y"); got != 1 {
		t.Errorf("Get(y) = %d, want 1", got)
	}
}

func TestCounterConcurrent(t *testing.T) {
	var c Counter
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 10 {
				c.Inc("hits")
			}
		}()
	}
	wg.Wait()
	if got := c.Get("hits"); got != 1000 {
		t.Errorf("Get(hits) after concurrent Inc = %d, want 1000", got)
	}
}
