# 19 — Concurrent map writes

**Difficulty:** Hard · **Type:** Predict the problem, then implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/maps/19-concurrent-map-access) · [maps.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/19-concurrent-map-access/maps.go) · [maps_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/maps/19-concurrent-map-access/maps_test.go)

## Scenario

A web handler counts page views in a shared map. Every request runs in its own goroutine:

```go
views := map[string]int{}

for i := 0; i < 1000; i++ {
	go func() {
		views["/home"]++
	}()
}
```

With enough goroutines, the program often stops with:

```text
fatal error: concurrent map writes
```

**Answer:** This is not a panic that `recover` can catch. The runtime detects the conflicting writes and stops the whole program. A Go map is not safe for concurrent writes, and a write racing with a read can also trigger the error. Even when the program does not crash, the final count is not reliable, because increments are lost.

## Task

In `maps.go`, implement `SafeCounter`, a counter that is safe to use from many goroutines:

- `(*SafeCounter) Inc(key string)` — add 1 to the count for `key`.
- `(*SafeCounter) Get(key string) int` — the current count for `key`, or `0` if it was never incremented.
- `(*SafeCounter) Snapshot() map[string]int` — a copy of all the counts. Changing the copy must not change the counter. For no counts, return an empty map that is not `nil`.

The zero value of `SafeCounter` must be ready to use, so there is no constructor. Store the counts in a field named `counts`, and protect them with the `sync.RWMutex` field `mu`.

Do not change the method signatures.

## Run the tests

```bash
go test ./topics/maps/19-concurrent-map-access
go test -race ./topics/maps/19-concurrent-map-access
```

The tests fail until you implement the methods. The `-race` run also reports data races, even in runs where the program does not crash.

## Hints

- `Inc` takes the write lock with `Lock`. `Get` and `Snapshot` take the read lock with `RLock`.
- The map is `nil` in a zero-value `SafeCounter`. Create it inside `Inc` before the first write (see exercise 02).
- `Snapshot` copies every entry into a new map while it holds the read lock.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Inc` holds the write lock for the whole read-modify-write `counts[key]++`. Two goroutines cannot interleave there, so no increments are lost and the map is never written by two goroutines at once.
- `Get` and `Snapshot` use the read lock. Many readers can run together, but a reader never sees a half-finished write.
- Creating the map lazily in `Inc` makes the zero value usable. Reading a `nil` map is safe, so `Get` needs no check.
- `Snapshot` returns a new map. The caller can change it freely, and the counter does not see the change.

```go
type SafeCounter struct {
	mu     sync.RWMutex
	counts map[string]int
}

func (c *SafeCounter) Inc(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.counts == nil {
		c.counts = make(map[string]int)
	}
	c.counts[key]++
}

func (c *SafeCounter) Get(key string) int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.counts[key]
}

func (c *SafeCounter) Snapshot() map[string]int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make(map[string]int, len(c.counts))
	for k, v := range c.counts {
		out[k] = v
	}
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/maps/19-concurrent-map-access`, and add `-race` to see the race detector pass.

</details>
