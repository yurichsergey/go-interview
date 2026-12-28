# 17 — A sharded counter

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/17-sharded-counter) · [scheduler.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/17-sharded-counter/scheduler.go) · [scheduler_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/17-sharded-counter/scheduler_test.go)

## Task

In `scheduler.go`, implement a counter that is split into shards. Each goroutine adds to its own shard, so the goroutines do not all update one shared value.

- `NewShardedCounter(shards int) *ShardedCounter` — make a counter with `shards` shards, all zero.
- `(c *ShardedCounter) Add(shard int, delta int64)` — add `delta` to one shard. `shard` is between 0 and `shards-1`. Safe to call from many goroutines at once.
- `(c *ShardedCounter) Total() int64` — return the sum of all shards. Safe to call from many goroutines at once.

Do not change the signatures.

## Run the tests

```bash
go test ./topics/concurrency/scheduler/17-sharded-counter
```

The tests fail until you implement the functions.

## Hints

- Use one `atomic.Int64` per shard, as a slice.
- `Add` updates one shard. `Total` loads each shard and adds them up.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Goroutines that add to different shards do not wait on one shared counter, so there is less contention. Each atomic is only updated by its own goroutine most of the time.
- `Total` is not a single moment's snapshot if writers are still running. It is correct once the writers have finished, which is when the test reads it.
- This sketch leaves out one detail. Two adjacent `atomic.Int64` values can share one cache line, and then the cores still fight over that line (false sharing). Padding each shard to its own cache line helps more. The pitfalls chapter covers it.

```go
type ShardedCounter struct {
	shards []atomic.Int64
}

func NewShardedCounter(shards int) *ShardedCounter {
	return &ShardedCounter{shards: make([]atomic.Int64, shards)}
}

func (c *ShardedCounter) Add(shard int, delta int64) {
	c.shards[shard].Add(delta)
}

func (c *ShardedCounter) Total() int64 {
	var total int64
	for i := range c.shards {
		total += c.shards[i].Load()
	}
	return total
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/scheduler/17-sharded-counter`.

</details>
