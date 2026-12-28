# 05 — A counter with a mutex

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/05-mutex-counter) · [mutex.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/05-mutex-counter/mutex.go) · [mutex_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/05-mutex-counter/mutex_test.go)

## Task

In `mutex.go`, implement a counter that is safe for concurrent use:

- `(c *Counter) Inc()` — add 1 to the counter.
- `(c *Counter) Value() int` — return the current count.

The zero value of `Counter` is a counter at 0, so `var c Counter` is ready to use. Protect the count with a `sync.Mutex`, and use `defer` to unlock.

Do not change the signatures.

## Run the tests

```bash
go test ./topics/concurrency/mutex/05-mutex-counter
```

The tests fail until you implement the methods. Check your code with the race detector too: `go test -race`.

## Hints

- Put `mu sync.Mutex` and `n int` in the struct.
- Lock at the start of each method and `defer` the unlock on the next line.
- A value that holds a mutex must not be copied, so use pointer receivers.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each method takes the lock before it touches `n`, so no two increments can interleave.
- `defer c.mu.Unlock()` runs on every return path, so the lock is never left held.
- Pointer receivers matter: with a value receiver each call would copy the mutex, and the lock would protect nothing.

```go
type Counter struct {
	mu sync.Mutex
	n  int
}

func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/mutex/05-mutex-counter`.

</details>
