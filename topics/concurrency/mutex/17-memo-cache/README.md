# 17 — A cache that computes each key once

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/17-memo-cache) · [mutex.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/17-memo-cache/mutex.go) · [mutex_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/17-memo-cache/mutex_test.go)

## Task

In `mutex.go`, implement a cache of results. Many goroutines may ask for the same key at the same time, and the value must be computed only once.

- `NewMemoCache() *MemoCache` — return an empty cache.
- `(c *MemoCache) Get(key string, compute func() int) int` — return the cached value for `key`. If the key is not cached, call `compute`, store its result, and return it. Two goroutines that ask for the same missing key must not both call `compute`.

Use a `sync.Mutex` around the map, and hold the lock while `compute` runs. This makes calls for different keys wait for each other, which is acceptable for this exercise. `compute` must not call `Get` on the same cache, because the lock is not reentrant.

Do not change the signatures.

## Run the tests

```bash
go test ./topics/concurrency/mutex/17-memo-cache
```

The tests fail until you implement the methods. Check your code with the race detector too: `go test -race`.

## Hints

- Lock at the start of `Get` and `defer` the unlock.
- Check the map first. If the key is there, return it.
- Otherwise call `compute`, store the result in the map, and return it. Because the lock is held, nobody else can start computing the same key.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The check and the store happen under the same lock, so only one goroutine can find the key missing and compute it. Everyone else waits, then finds the value in the map.
- Holding the lock during `compute` is the simplest correct design. Its cost is that a slow computation for one key blocks all the other keys. Later designs give each key its own lock or use `sync.Once` per key, but those are harder to get right.
- Do not call `Get` from inside `compute`. The inner call would try to take the lock the outer call already holds, and the goroutine would deadlock on itself.

```go
type MemoCache struct {
	mu     sync.Mutex
	values map[string]int
}

func NewMemoCache() *MemoCache {
	return &MemoCache{values: make(map[string]int)}
}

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
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/mutex/17-memo-cache`.

</details>
