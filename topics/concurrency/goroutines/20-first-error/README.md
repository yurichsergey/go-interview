# 20 — First error from a group of tasks

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/20-first-error) · [goroutines.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/20-first-error/goroutines.go) · [goroutines_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/20-first-error/goroutines_test.go)

## Task

In `goroutines.go`, implement:

- `FirstError(tasks []func() error) error` — run every task in its own goroutine. Return the first error reported, in time order: the error of the task that failed first. Return `nil` if every task succeeded, or if there are no tasks.

`FirstError` must wait for every task to finish before it returns, even after it has seen an error. Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/goroutines/20-first-error
```

The tests fail until you implement the function.

## Hints

- Report errors through a channel, and make it buffered with room for one error per task.
- Use a `sync.WaitGroup` to know when all tasks are done, then close the channel.
- After the channel is closed and drained, a receive returns the zero value, `nil`. That is your "no error" answer.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each task sends its error only when it fails. The channel keeps errors in the order they were sent, so the first receive returns the first error in time.
- The WaitGroup makes sure every task has finished before the channel is closed. `FirstError` does not return early, so no task is left running in the background. That is the guarantee the spec asks for.
- The buffer has room for one error per task. Every sender can finish without waiting for `FirstError` to read, so there is no goroutine leak.
- If no task failed, the channel is closed and empty, and `<-errs` returns `nil`. So the same line handles both the error case and the no-error case.

Compare this with exercise 16 (`RunAll`). That one returns every error, in task order. `FirstError` returns only one, chosen by time. The test uses one failing task, so its result does not depend on timing.

```go
func FirstError(tasks []func() error) error {
	errs := make(chan error, len(tasks))

	var wg sync.WaitGroup
	for _, task := range tasks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := task(); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)

	return <-errs
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/goroutines/20-first-error`.

</details>
