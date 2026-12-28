//go:build solution

package exercise

import "sync"

// MemoCache caches int results by key. For each key, the compute function runs
// at most once, even when many goroutines ask for the key at the same time.
type MemoCache struct {
	mu     sync.Mutex
	values map[string]int
}

// NewMemoCache returns an empty cache.
func NewMemoCache() *MemoCache {
	return &MemoCache{values: make(map[string]int)}
}

// Get returns the cached value for key. If key is not cached, it calls compute,
// stores the result, and returns it. compute must not call Get on the same
// cache.
func (c *MemoCache) Get(key string, compute func() int) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.values[key]; ok {
		return v
	}
	v := compute()
	c.values[key] = v
	return v
}
