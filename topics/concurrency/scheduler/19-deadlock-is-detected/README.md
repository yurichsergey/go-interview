# 19 — Deadlock

**Difficulty:** Hard · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/19-deadlock-is-detected) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/19-deadlock-is-detected/main.go)

## Question

```go
func main() {
	jobs := make(chan int)
	results := make(chan int)

	go func() {
		<-jobs // takes one job, then returns without sending a result
	}()

	jobs <- 1
	fmt.Println("job sent")
	fmt.Println("result:", <-results)
}
```

Predict what the program prints to standard output, and what happens next. Compare this with exercise 12. Why does the runtime stop this program, when a leaked goroutine does not stop one?

Run it: `go run ./topics/concurrency/scheduler/19-deadlock-is-detected`

<details markdown="1">
<summary>Answer</summary>

```text
job sent
fatal error: all goroutines are asleep - deadlock!

goroutine 1 [chan receive]:
...
exit status 2
```

**Explanation**

- The worker receives the one job and returns without sending a result. No goroutine is left that could send on `results`.
- `main` waits forever on `<-results`. The runtime sees that every goroutine is blocked, and that no timer or I/O could wake one of them. It then stops the program with `fatal error: all goroutines are asleep - deadlock!` and exit status 2.
- In exercise 12, `main` was running, so the leaked goroutines did not matter. The deadlock check only happens when `main` is blocked too.
- The fatal error goes to standard error, not standard output. The goroutine dump after it shows where each goroutine is blocked. Only the first line matters for the program's logic.

</details>
