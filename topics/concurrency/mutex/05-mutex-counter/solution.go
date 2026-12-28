//go:build solution

package exercise

import "sync"

// Counter is a counter that is safe for concurrent use. Its zero value is a
// counter at 0.
type Counter struct {
	mu sync.Mutex
	n  int
}

// Inc adds 1 to the counter.
func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

// Value returns the current count.
func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}
