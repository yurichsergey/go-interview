# 16 — Retry until cancelled

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/16-retry) · [context.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/16-retry/context.go) · [context_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/16-retry/context_test.go)

## Task

In `context.go`, implement:

- `Retry(ctx context.Context, attempts int, f func() error) error` — call `f` up to `attempts` times, and return `nil` as soon as it succeeds. If every attempt fails, return the error from the last one. Before every attempt, including the first, check `ctx`. If it is done, stop and return `ctx.Err()`.

`attempts` is at least 1. Do not change the signature. The test cancels the context from inside `f`, so the check before the next attempt matters.

## Run the tests

```bash
go test ./topics/concurrency/context/16-retry
```

The tests fail until you implement the function.

## Hints

- A loop of `attempts` iterations. Check `ctx.Err()` at the top of each one.
- Keep the error from the most recent call to `f`, so you can return it at the end.
- Return early as soon as `f` returns `nil`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Checking `ctx.Err()` before each attempt means a cancelled context never starts another call to `f`. The test with the cancelled context confirms that `f` runs zero times.
- The check is between attempts, so a cancel from inside `f` stops the retries. The caller then gets `context.Canceled` rather than the failure from `f`.
- The function does not wait between attempts. A real retry usually adds a backoff, which would use `select` on `ctx.Done()` and a timer, as in exercise 05.

```go
func Retry(ctx context.Context, attempts int, f func() error) error {
	var err error
	for range attempts {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err = f(); err == nil {
			return nil
		}
	}
	return err
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/context/16-retry`.

</details>
