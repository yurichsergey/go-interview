//go:build solution

package exercise

import "sync/atomic"

// ShardedCounter is a counter split into shards. Each goroutine can add to its
// own shard, so the goroutines do not all update one shared value.
type ShardedCounter struct {
	shards []atomic.Int64
}

// NewShardedCounter returns a counter with the given number of shards, all zero.
func NewShardedCounter(shards int) *ShardedCounter {
	return &ShardedCounter{shards: make([]atomic.Int64, shards)}
}

// Add adds delta to one shard. shard is between 0 and the number of shards
// minus one. It is safe to call from many goroutines at once.
func (c *ShardedCounter) Add(shard int, delta int64) {
	c.shards[shard].Add(delta)
}

// Total returns the sum of all shards. It is safe to call from many goroutines
// at once.
func (c *ShardedCounter) Total() int64 {
	var total int64
	for i := range c.shards {
		total += c.shards[i].Load()
	}
	return total
}
