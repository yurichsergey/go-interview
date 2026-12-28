//go:build solution

package exercise

import "sync"

// SafeCounter counts events per key. It is safe for concurrent use, and its
// zero value is ready to use. Store the counts in a field named counts, and
// protect them with mu.
type SafeCounter struct {
	mu     sync.RWMutex
	counts map[string]int
}

// Inc adds 1 to the count for key.
func (c *SafeCounter) Inc(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.counts == nil {
		c.counts = make(map[string]int)
	}
	c.counts[key]++
}

// Get returns the count for key, or 0 if key was never incremented.
func (c *SafeCounter) Get(key string) int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.counts[key]
}

// Snapshot returns a copy of all counts. Changing the copy does not change the
// counter. It returns an empty, non-nil map when nothing was counted.
func (c *SafeCounter) Snapshot() map[string]int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make(map[string]int, len(c.counts))
	for k, v := range c.counts {
		out[k] = v
	}
	return out
}
