//go:build solution

package exercise

import "sync"

// Cache is a string-keyed cache that is safe for concurrent use. Store the
// entries in a field named data, and guard them with mu.
type Cache struct {
	mu   sync.Mutex
	data map[string]string
}

// NewCache returns an empty cache.
func NewCache() *Cache {
	return &Cache{data: make(map[string]string)}
}

// Set stores value under key, replacing any previous value.
func (c *Cache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = value
}

// Get returns the value stored under key and whether it was found.
func (c *Cache) Get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.data[key]
	return v, ok
}

// Delete removes key from the cache. Deleting a missing key does nothing.
func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, key)
}

// GetOrCompute returns the value stored under key. If key is missing, it calls
// compute, stores the result and returns it. Call compute while holding the
// lock, so that compute runs at most once per key even when many goroutines
// ask for the same key at the same time.
func (c *Cache) GetOrCompute(key string, compute func() string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.data[key]; ok {
		return v
	}
	v := compute()
	c.data[key] = v
	return v
}
