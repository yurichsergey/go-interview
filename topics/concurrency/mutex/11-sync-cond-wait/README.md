# 11 — Waiting on a sync.Cond

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/11-sync-cond-wait) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/11-sync-cond-wait/main.go)

## Question

```go
func main() {
	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	ready := false
	done := make(chan string)

	go func() {
		mu.Lock()
		for !ready {
			cond.Wait()
		}
		mu.Unlock()
		done <- "waiter woke"
	}()

	mu.Lock()
	ready = true
	cond.Signal()
	mu.Unlock()

	fmt.Println(<-done)
}
```

Predict the output. The waiter may start before or after `ready` is set. Does the output change?

Run it: `go run ./topics/concurrency/mutex/11-sync-cond-wait`

<details markdown="1">
<summary>Answer</summary>

```text
waiter woke
```

**Explanation**

- `cond.Wait` releases the lock and puts the goroutine to sleep. When it wakes, it takes the lock again before it returns.
- The `for !ready` loop checks the condition each time, because a wake-up only means "something may have changed". If `ready` is already true when the waiter starts, the loop skips `Wait` entirely.
- A `Signal` with no waiting goroutine does nothing, and it is not remembered. The loop covers that case: the waiter sees `ready` and does not need the signal.
- Always wait in a loop, never in an `if`. Several waiters can wake for one signal, and by the time one of them runs, the condition may be false again.
- `Cond` suits "wait until a state changes". For a plain "done" event, a channel is usually simpler.

</details>
