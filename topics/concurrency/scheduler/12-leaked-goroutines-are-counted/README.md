# 12 — Leaked goroutines are counted

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/12-leaked-goroutines-are-counted) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/12-leaked-goroutines-are-counted/main.go)

## Question

```go
func leak(ch chan<- int) {
	go func() {
		ch <- 1
	}()
}

func main() {
	ch := make(chan int)
	for range 2 {
		leak(ch)
	}

	for runtime.NumGoroutine() < 3 {
		runtime.Gosched()
	}
	fmt.Println("goroutines:", runtime.NumGoroutine())
}
```

Predict the output. Nobody receives from `ch`. Does the leak stop the program, and does `runtime.NumGoroutine` count the leaked goroutines?

Run it: `go run ./topics/concurrency/scheduler/12-leaked-goroutines-are-counted`

<details markdown="1">
<summary>Answer</summary>

```text
goroutines: 3
```

**Explanation**

- Each call to `leak` starts a goroutine that sends on `ch`. Nothing ever receives, so both goroutines stay blocked forever. That is a goroutine leak.
- A leak does not stop the program, but the leaked goroutines still count in `runtime.NumGoroutine()`. Together with `main`, the count is 3.
- The loop waits until both goroutines have started. Right after `leak` returns, the count may still be 1, so without the loop the output would change from run to run.
- Tests use this to find leaks: count before the code runs, run it, wait, and count again. A count that keeps growing points to a leak.

</details>
