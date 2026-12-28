# 10 — Counting goroutines

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/10-counting-goroutines) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/10-counting-goroutines/main.go)

## Question

```go
func main() {
	release := make(chan struct{})
	ready := make(chan struct{})

	for range 3 {
		go func() {
			ready <- struct{}{}
			<-release
		}()
	}
	for range 3 {
		<-ready
	}

	fmt.Println("goroutines:", runtime.NumGoroutine())
	close(release)
}
```

Predict the output. Why is the number not 3?

Run it: `go run ./topics/concurrency/goroutines/10-counting-goroutines`

<details markdown="1">
<summary>Answer</summary>

```text
goroutines: 4
```

**Explanation**

- `runtime.NumGoroutine()` counts every running goroutine, including `main`. Three workers plus `main` make 4.
- Each worker sends on `ready` and then blocks on `release`. `main` receives three times, so all workers have reached the block before the count is taken. That is why the number is stable.
- Without the `ready` channels, the count could be taken before the goroutines started, and the output would change from run to run.
- `runtime.NumGoroutine()` is useful in tests to find goroutine leaks. Compare the count before and after the code runs.

</details>
