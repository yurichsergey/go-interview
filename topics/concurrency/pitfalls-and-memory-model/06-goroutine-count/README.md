# 06 — A goroutine that never returns is still counted

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/06-goroutine-count) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/06-goroutine-count/main.go)

## Question

```go
func main() {
	before := runtime.NumGoroutine()
	block := make(chan struct{})
	go func() {
		<-block
	}()
	fmt.Println(before, runtime.NumGoroutine())
}
```

Predict the two numbers. `before` is the count when only `main` is running. The new goroutine waits on `block`, and nothing closes it. Is the new goroutine counted straight away?

Run it: `go run ./topics/concurrency/pitfalls-and-memory-model/06-goroutine-count`

<details markdown="1">
<summary>Answer</summary>

```text
1 2
```

**Explanation**

- `runtime.NumGoroutine` counts every goroutine that has been started and has not finished. The `go` statement starts the goroutine, so it is counted at once, even before it has run.
- The goroutine waits on `block`, which is never closed, so it never finishes. It stays in the count for the rest of the program.
- A count that keeps growing over time is the usual sign of a goroutine leak. Check the count in a test before and after the work, and make sure it returns to the starting value.
- Leaks are hard to see in a short program, so the count is a useful test assertion.

</details>
