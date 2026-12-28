# 10 — Exiting is not instant

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/10-exit-is-asynchronous) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/10-exit-is-asynchronous/main.go)

## Question

```go
func main() {
	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
		}()
	}
	wg.Wait()

	for runtime.NumGoroutine() > 1 {
		runtime.Gosched()
	}
	fmt.Println("all exited")
}
```

Predict the output. The WaitGroup is done, so why is the loop there? Could `runtime.NumGoroutine()` still be above 1 right after `wg.Wait()`?

Run it: `go run ./topics/concurrency/scheduler/10-exit-is-asynchronous`

<details markdown="1">
<summary>Answer</summary>

```text
all exited
```

**Explanation**

- `wg.Done` runs in a defer, just before the goroutine returns. When `wg.Wait` returns, the goroutines are almost finished, but the runtime may not have removed them yet.
- So `runtime.NumGoroutine()` can still be above 1 right after `Wait`. The loop polls until only `main` is left. `Gosched` gives the exiting goroutines time to finish.
- The program always prints `all exited`. Only the way it gets there depends on timing.
- This polling is a common pattern in tests that look for goroutine leaks. A check that reads `NumGoroutine` once, right after `Wait`, can fail for no real reason.

</details>
