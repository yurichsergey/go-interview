# 15 — A buffer pool

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/15-buffer-pool) · [mutex.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/15-buffer-pool/mutex.go) · [mutex_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/15-buffer-pool/mutex_test.go)

## Task

In `mutex.go`, implement a pool of `*bytes.Buffer` values, to save allocations in code that formats many messages.

- `NewBufferPool() *BufferPool` — return a pool.
- `(p *BufferPool) Get() *bytes.Buffer` — return an empty buffer. Reuse one from the pool when there is one, and otherwise make a new one.
- `(p *BufferPool) Put(b *bytes.Buffer)` — empty `b` and return it to the pool, so the next `Get` can reuse it.

Use a `sync.Pool` inside the `BufferPool`. Every buffer that `Get` returns must be empty, even if the buffer was used before.

Do not change the signatures.

## Run the tests

```bash
go test ./topics/concurrency/mutex/15-buffer-pool
```

The tests fail until you implement the functions. Check your code with the race detector too: `go test -race`.

## Hints

- `sync.Pool{New: ...}` makes a new value when the pool is empty. Its `New` function returns `any`, so `Get` needs a type assertion to `*bytes.Buffer`.
- `bytes.Buffer.Reset` empties the buffer and keeps its memory.
- Reset in `Put`, not in `Get`, so a buffer that holds old data never sits in the pool.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- A pool hands out values that were used before, so each `Put` must clean the value. `Reset` in `Put` means every value in the pool is already empty.
- `Get` can still return a fresh buffer, because the pool may be empty or may have been cleared by the garbage collector. The code must not assume a buffer comes back.
- The reuse saves allocations and garbage collection work in hot paths. Measure before you add a pool, because it makes the code harder to read.

```go
type BufferPool struct {
	pool sync.Pool
}

func NewBufferPool() *BufferPool {
	return &BufferPool{
		pool: sync.Pool{
			New: func() any { return new(bytes.Buffer) },
		},
	}
}

func (p *BufferPool) Get() *bytes.Buffer {
	return p.pool.Get().(*bytes.Buffer)
}

func (p *BufferPool) Put(b *bytes.Buffer) {
	b.Reset()
	p.pool.Put(b)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/mutex/15-buffer-pool`.

</details>
