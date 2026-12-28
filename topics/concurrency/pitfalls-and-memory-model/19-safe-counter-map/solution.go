//go:build solution

package exercise

import "sync"

// Counter counts events by key, and is safe for concurrent use. The zero value is a
// counter with no counts, ready to use.
type Counter struct {
	mu sync.Mutex
	m  map[string]int
}

// Inc adds 1 to the count for key.
func (c *Counter) Inc(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = make(map[string]int)
	}
	c.m[key]++
}

// Get returns the count for key. It returns 0 for a key that was never incremented.
func (c *Counter) Get(key string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.m[key]
}
