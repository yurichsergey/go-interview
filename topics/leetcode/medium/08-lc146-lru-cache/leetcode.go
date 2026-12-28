//go:build !solution

package exercise

import "container/list"

// LRUCache is a fixed-capacity cache that evicts the least recently used key.
// Keep a map from key to *list.Element for fast lookup, and a *list.List for
// the usage order, with the most recently used element at the front. Store
// them in fields named items and order.
type LRUCache struct {
	capacity int
	items    map[int]*list.Element
	order    *list.List
}

// NewLRUCache returns an empty cache that holds at most capacity entries.
func NewLRUCache(capacity int) *LRUCache {
	// TODO: implement
	return &LRUCache{}
}

// Get returns the value for key and true if it is present. A successful Get
// marks key as most recently used. If key is missing it returns 0 and false.
func (c *LRUCache) Get(key int) (int, bool) {
	// TODO: implement
	return 0, false
}

// Put sets the value for key. If key is new and the cache is full, Put first
// evicts the least recently used entry. Updating an existing key also marks it
// as most recently used. With capacity 0, Put does nothing.
func (c *LRUCache) Put(key, value int) {
	// TODO: implement
}
