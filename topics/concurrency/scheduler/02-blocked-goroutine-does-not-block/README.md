# 02 — A parked goroutine does not block the others

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/02-blocked-goroutine-does-not-block) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/02-blocked-goroutine-does-not-block/main.go)

## Question

```go
func main() {
	runtime.GOMAXPROCS(1)

	block := make(chan struct{})
	go func() {
		<-block
	}()

	result := make(chan string)
	go func() {
		result <- "worker ran"
	}()
	fmt.Println(<-result)

	close(block)
}
```

Predict the output. There is only one P here. Does the goroutine waiting on `block` stop the other one from running?

Run it: `go run ./topics/concurrency/scheduler/02-blocked-goroutine-does-not-block`

<details markdown="1">
<summary>Answer</summary>

```text
worker ran
```

**Explanation**

- With one P, only one goroutine runs Go code at a time. A goroutine that blocks on a channel is parked. It gives up its P and waits, and it uses no processor time.
- The goroutine waiting on `block` is parked, so the P is free for the sender. The sender puts `"worker ran"` on `result`, and `main` prints it.
- `close(block)` at the end wakes the parked goroutine so that it can exit. Even without it, the program would end when `main` returns.
- Blocking is cheap. That is why a Go program can have thousands of goroutines that are waiting on channels.

</details>
