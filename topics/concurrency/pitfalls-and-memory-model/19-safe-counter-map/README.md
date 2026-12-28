# 19 — A counter map that is safe to share

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/19-safe-counter-map) · [pitfalls.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/19-safe-counter-map/pitfalls.go) · [pitfalls_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/19-safe-counter-map/pitfalls_test.go)

## Task

In `pitfalls.go`, implement `Counter`, which counts events by key and can be used from many goroutines:

- `(c *Counter) Inc(key string)` — add 1 to the count for `key`.
- `(c *Counter) Get(key string) int` — return the count for `key`, or `0` if it was never incremented.

The zero value of `Counter` must work, so create the map on first use. Do not change the names or signatures.

## Run the tests

```bash
go test -race ./topics/concurrency/pitfalls-and-memory-model/19-safe-counter-map
```

The tests fail until you implement the methods. The test runs 100 goroutines that each increment 10 times, so a race would show up.

## Hints

- A Go map is not safe for concurrent writes. A `sync.Mutex` in the struct protects it.
- Lock at the start of each method, and `defer` the unlock on the next line.
- Writing to a nil map panics, so create it in `Inc` when it is still `nil`. `Get` can read a nil map without a check.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The mutex makes each `Inc` and `Get` run one at a time, so the map is never written by two goroutines at once.
- The map is created lazily in `Inc`, which keeps the zero value usable. Reading a nil map in `Get` is safe and returns `0`.
- Both methods use pointer receivers, because they change the struct and the mutex must not be copied.

```go
type Counter struct {
	mu sync.Mutex
	m  map[string]int
}

func (c *Counter) Inc(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = make(map[string]int)
	}
	c.m[key]++
}

func (c *Counter) Get(key string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.m[key]
}
```

The same code is in `solution.go`. Check it with `go test -race -tags solution ./topics/concurrency/pitfalls-and-memory-model/19-safe-counter-map`.

</details>
