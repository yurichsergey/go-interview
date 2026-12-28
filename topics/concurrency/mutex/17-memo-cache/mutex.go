//go:build !solution

package exercise

// MemoCache caches int results by key. For each key, the compute function runs
// at most once, even when many goroutines ask for the key at the same time.
type MemoCache struct{}

// NewMemoCache returns an empty cache.
func NewMemoCache() *MemoCache {
	// TODO: implement
	return &MemoCache{}
}

// Get returns the cached value for key. If key is not cached, it calls compute,
// stores the result, and returns it. compute must not call Get on the same
// cache.
func (c *MemoCache) Get(key string, compute func() int) int {
	// TODO: implement
	return 0
}
