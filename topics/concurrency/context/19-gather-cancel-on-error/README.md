# 19 — Gather with cancel on the first error

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/19-gather-cancel-on-error) · [context.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/19-gather-cancel-on-error/context.go) · [context_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/19-gather-cancel-on-error/context_test.go)

## Task

In `context.go`, implement:

- `Gather(ctx context.Context, fns ...func(context.Context) (int, error)) ([]int, error)` — run every function in its own goroutine, each with a context. When one returns an error, cancel the context, so the others can stop. Wait for all of them, then return:
  - `results`, with one entry per function, in order. An entry is `0` if its function returned an error.
  - the first error reported in time, or `nil` if every function succeeded.

Do not change the signature. Think about what the others see when the first one fails: they get the cancellation, and they may return their own errors after it.

## Run the tests

```bash
go test ./topics/concurrency/context/19-gather-cancel-on-error
```

The tests fail until you implement the function.

## Hints

- Make a child context with `context.WithCancel(ctx)`, and call `defer cancel()`.
- Record the first error with a `sync.Once`, as in the `Group` exercise in the WaitGroup chapter.
- Store the error **before** you cancel. If you cancel first, another goroutine could report its cancel error before yours is recorded.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each function gets the child context. When one fails, the cancel reaches the others, which can return early.
- The error is recorded before `cancel()`. A function that is woken by the cancel returns `context.Canceled`, but by then the real error is already stored, so the first error is the real one.
- `Wait` still waits for every goroutine, including the ones that are cancelled. This means `Gather` never returns while work is still running.
- The `defer cancel()` releases the child context once `Gather` returns, even if no function failed.

```go
func Gather(ctx context.Context, fns ...func(context.Context) (int, error)) ([]int, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make([]int, len(fns))
	var firstErr error
	var once sync.Once

	var wg sync.WaitGroup
	for i, fn := range fns {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := fn(ctx)
			if err != nil {
				once.Do(func() { firstErr = err })
				cancel()
				return
			}
			results[i] = v
		}()
	}
	wg.Wait()
	return results, firstErr
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/context/19-gather-cancel-on-error`.

</details>
