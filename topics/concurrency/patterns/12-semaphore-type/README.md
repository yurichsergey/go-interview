# 12 — A semaphore type built on a channel

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/12-semaphore-type) · [patterns.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/12-semaphore-type/patterns.go) · [patterns_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/12-semaphore-type/patterns_test.go)

## Task

In `patterns.go`, the stub declares a `Semaphore` struct with a channel field. Implement its three methods, and the constructor:

- `NewSemaphore(n int) *Semaphore` — make a semaphore with `n` slots.
- `(s *Semaphore) Acquire()` — take a slot, waiting until one is free.
- `(s *Semaphore) Release()` — give a slot back. It must follow an `Acquire`.
- `(s *Semaphore) TryAcquire() bool` — take a slot if one is free now, and return `true`. Otherwise return `false` at once.

Do not change the names or signatures.

## Run the tests

```bash
go test -race ./topics/concurrency/patterns/12-semaphore-type
```

The tests fail until you implement the methods.

## Hints

- A buffered channel of `struct{}` is a semaphore. A send acquires a slot, and a receive releases one.
- `TryAcquire` is a send inside a `select` with a `default` case.
- Make the channel in `NewSemaphore`. A nil channel would block forever.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The buffer size is the number of slots. A send fills a slot and blocks when the buffer is full, which is the wait in `Acquire`.
- A receive frees a slot, so `Release` is just a receive.
- `TryAcquire` uses `select` with `default`, so it never waits. This is the non-blocking form of a send.
- Go's `golang.org/x/sync/semaphore` package does the same with weights and context support. The channel version is enough for most cases.

```go
func NewSemaphore(n int) *Semaphore {
	return &Semaphore{ch: make(chan struct{}, n)}
}

func (s *Semaphore) Acquire() {
	s.ch <- struct{}{}
}

func (s *Semaphore) Release() {
	<-s.ch
}

func (s *Semaphore) TryAcquire() bool {
	select {
	case s.ch <- struct{}{}:
		return true
	default:
		return false
	}
}
```

The same code is in `solution.go`. Check it with `go test -race -tags solution ./topics/concurrency/patterns/12-semaphore-type`.

</details>
