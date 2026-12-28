# 13 — Run tasks in parallel and return an error

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/13-first-error) · [patterns.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/13-first-error/patterns.go) · [patterns_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/13-first-error/patterns_test.go)

## Task

In `patterns.go`, implement `FirstError(tasks []func() error) error`. It runs every task at the same time, waits for all of them, and returns an error:

- If every task returns `nil`, return `nil`.
- If one or more tasks fail, return one of their errors. The test accepts any of them, because the order of the tasks is not fixed.
- With no tasks, return `nil`.

All tasks must finish before the function returns, even after one has failed. Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/patterns/13-first-error
```

The tests fail until you implement the function.

## Hints

- Start one goroutine per task, and count them with a `sync.WaitGroup`.
- Keep the first error with a mutex, so two goroutines do not write at the same time.
- Check whether the error is already set before you store a new one.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each task runs in its own goroutine, so a slow task does not hold up the others.
- The mutex guards `firstErr`, which several goroutines may write. The `nil` check means the first error stays put.
- `wg.Wait` runs after every task, so no task is left running when the function returns. The test checks that all three tasks ran.
- This is a simplified `errgroup`. The real one also cancels the remaining tasks through a context, which this version does not do.

```go
func FirstError(tasks []func() error) error {
	var (
		mu       sync.Mutex
		firstErr error
		wg       sync.WaitGroup
	)
	for _, task := range tasks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := task(); err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return firstErr
}
```

The same code is in `solution.go`. Check it with `go test -race -tags solution ./topics/concurrency/patterns/13-first-error`.

</details>
