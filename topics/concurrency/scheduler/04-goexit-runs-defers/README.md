# 04 — Goexit runs the deferred calls

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/04-goexit-runs-defers) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/04-goexit-runs-defers/main.go)

## Question

```go
func main() {
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer fmt.Println("deferred call runs")
		runtime.Goexit()
		fmt.Println("never printed")
	}()
	<-done
	fmt.Println("main continues")
}
```

Predict every line the program prints. Does `runtime.Goexit` run the deferred calls?

Run it: `go run ./topics/concurrency/scheduler/04-goexit-runs-defers`

<details markdown="1">
<summary>Answer</summary>

```text
deferred call runs
main continues
```

**Explanation**

- `runtime.Goexit` ends the calling goroutine. It is not a panic: it cannot be recovered, and the program keeps running.
- Before the goroutine ends, `Goexit` runs its deferred calls in reverse order. `Println` was deferred last, so it runs first, and then `close(done)` runs.
- The line `never printed` is skipped, because the goroutine ends at `Goexit`.
- If `main` itself calls `Goexit`, the other goroutines keep running, and when they all end the program fails with `no goroutines (main called runtime.Goexit) - deadlock!`. Do not do that in real code.

</details>
