# 05 — Wait for a list of functions

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/05-wait-all) · [waitgroup.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/05-wait-all/waitgroup.go) · [waitgroup_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/05-wait-all/waitgroup_test.go)

## Task

In `waitgroup.go`, implement:

- `WaitAll(fns ...func())` — run every function in its own goroutine. Return only after all of them have finished. With no functions, return at once.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/waitgroup/05-wait-all
```

The tests fail until you implement the function.

## Hints

- Use a `sync.WaitGroup`. Call `Add(1)` before each `go` statement.
- Call `defer wg.Done()` first in each goroutine.
- Call `wg.Wait()` once, after the loop.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Add(1)` runs in the loop, before its goroutine starts. If it ran inside the goroutine, `Wait` could return before the goroutine had registered itself.
- `defer wg.Done()` runs even if `fn` panics. Without it, `Wait` would block forever after a panic.
- With no functions the counter stays at zero, so `Wait` returns at once.

```go
func WaitAll(fns ...func()) {
	var wg sync.WaitGroup
	for _, fn := range fns {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fn()
		}()
	}
	wg.Wait()
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/waitgroup/05-wait-all`.

</details>
