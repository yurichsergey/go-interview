# 17 — Give a function a time limit

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/17-with-timeout-result) · [context.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/17-with-timeout-result/context.go) · [context_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/17-with-timeout-result/context_test.go)

## Task

Some functions have no context and cannot be cancelled. In `context.go`, implement:

- `WithTimeoutResult(ctx context.Context, d time.Duration, f func() int) (int, error)` — run `f` and return its result. If `f` has not returned within `d`, or if `ctx` is done first, return `0` and the context's error (`context.DeadlineExceeded` or `context.Canceled`).

Run `f` in a goroutine. After a timeout it keeps running, and its result is thrown away. Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/context/17-with-timeout-result
```

The tests fail until you implement the function.

## Hints

- `context.WithTimeout(ctx, d)` gives you one context that covers both the timeout and the parent's cancel.
- Put the result of `f` on a channel, and `select` between that channel and `ctx.Done()`.
- Use a buffered channel for the result. Otherwise the goroutine would block on the send after a timeout, because nobody reads it any more.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `WithTimeout` combines both reasons to stop waiting. The `select` then needs only one `Done` case, and `ctx.Err()` gives the right error for either the deadline or the parent's cancel.
- The buffer of 1 lets `f` finish after a timeout. Without it, the goroutine would be stuck on the send, which is a leak.
- The function cannot be stopped. Only the caller stops waiting. A function that takes a context itself is the better design, and a later exercise uses one.

```go
func WithTimeoutResult(ctx context.Context, d time.Duration, f func() int) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, d)
	defer cancel()

	result := make(chan int, 1)
	go func() {
		result <- f()
	}()

	select {
	case v := <-result:
		return v, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/context/17-with-timeout-result`.

</details>
