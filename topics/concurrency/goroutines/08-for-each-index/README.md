# 08 — For each index, in parallel

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/08-for-each-index) · [goroutines.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/08-for-each-index/goroutines.go) · [goroutines_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/08-for-each-index/goroutines_test.go)

## Task

In `goroutines.go`, implement:

- `ForEachIndex(n int, f func(i int))` — call `f(i)` for every `i` from `0` to `n-1`, each in its own goroutine. Return only after all the calls have finished.

Do not change the signature. The calls may run in any order, so `f` must not depend on the order.

## Run the tests

```bash
go test ./topics/concurrency/goroutines/08-for-each-index
```

The tests fail until you implement the function.

## Hints

- This is the `sync.WaitGroup` pattern: `Add(1)` before each `go`, `Done` in a `defer` inside the goroutine, and `Wait` at the end.
- `for i := range n` works with an integer in Go 1.22 and later.
- Call `wg.Done()` with `defer`, so it runs even if `f` panics.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each `Add(1)` happens before its `go` statement. If `Add` were inside the goroutine, `Wait` could return before the goroutine had started (see the waitgroup chapter).
- `defer wg.Done()` runs `Done` even when `f` panics. Without it, `Wait` would block forever after a panic that is recovered elsewhere.
- Since `Wait` returns only after every `Done`, the caller can read whatever `f` wrote, with no extra synchronization.

```go
func ForEachIndex(n int, f func(i int)) {
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f(i)
		}()
	}
	wg.Wait()
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/goroutines/08-for-each-index`.

</details>
