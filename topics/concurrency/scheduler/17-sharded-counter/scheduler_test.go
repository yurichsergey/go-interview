package exercise

import (
	"sync"
	"testing"
)

func TestShardedCounterSumsAllShards(t *testing.T) {
	c := NewShardedCounter(4)
	c.Add(0, 5)
	c.Add(1, 10)
	c.Add(3, -3)
	if got := c.Total(); got != 12 {
		t.Errorf("Total() = %d, want 12", got)
	}
}

func TestShardedCounterConcurrentAdds(t *testing.T) {
	const workers = 8
	const adds = 1000
	c := NewShardedCounter(workers)

	var wg sync.WaitGroup
	for w := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range adds {
				c.Add(w, 1)
			}
		}()
	}
	wg.Wait()

	if got := c.Total(); got != workers*adds {
		t.Errorf("Total() = %d, want %d", got, workers*adds)
	}
}

func TestShardedCounterStartsAtZero(t *testing.T) {
	if got := NewShardedCounter(3).Total(); got != 0 {
		t.Errorf("new counter Total() = %d, want 0", got)
	}
}
