//go:build !solution

package exercise

// ShardedCounter is a counter split into shards. Each goroutine can add to its
// own shard, so the goroutines do not all update one shared value.
type ShardedCounter struct{}

// NewShardedCounter returns a counter with the given number of shards, all zero.
func NewShardedCounter(shards int) *ShardedCounter {
	// TODO: implement
	return &ShardedCounter{}
}

// Add adds delta to one shard. shard is between 0 and the number of shards
// minus one. It is safe to call from many goroutines at once.
func (c *ShardedCounter) Add(shard int, delta int64) {
	// TODO: implement
}

// Total returns the sum of all shards. It is safe to call from many goroutines
// at once.
func (c *ShardedCounter) Total() int64 {
	// TODO: implement
	return 0
}
