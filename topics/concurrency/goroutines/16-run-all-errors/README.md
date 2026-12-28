# 16 — Run every task and keep each error

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/16-run-all-errors) · [goroutines.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/16-run-all-errors/goroutines.go) · [goroutines_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/16-run-all-errors/goroutines_test.go)

## Task

In `goroutines.go`, implement:

- `RunAll(tasks []func() error) []error` — run every task in its own goroutine and wait for all of them. Return one error per task, in the same order as `tasks`: `errs[i]` is the error from `tasks[i]`, or `nil` if it succeeded.

`RunAll` never stops early. A failing task must not stop the others. Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/goroutines/16-run-all-errors
```

The tests fail until you implement the function.

## Hints

- Create `errs` with `make([]error, len(tasks))`, then write `errs[i]` from each goroutine.
- The index is the position in `tasks`, so the result keeps the order even though the goroutines finish in any order.
- Wait with a `sync.WaitGroup` before you return.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each goroutine writes its own slot `errs[i]`, so the order of results is the order of `tasks` and no lock is needed.
- The loop variables `i` and `task` are per iteration (Go 1.22), so each goroutine runs its own task.
- Compare this with exercise 20 (`FirstError`). That one returns a single error, and it is the first one to happen in time, not in task order.

```go
func RunAll(tasks []func() error) []error {
	errs := make([]error, len(tasks))

	var wg sync.WaitGroup
	for i, task := range tasks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = task()
		}()
	}
	wg.Wait()
	return errs
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/goroutines/16-run-all-errors`.

</details>
