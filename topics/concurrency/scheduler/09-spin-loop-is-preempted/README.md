# 09 — A spinning loop is preempted

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/09-spin-loop-is-preempted) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/09-spin-loop-is-preempted/main.go)

## Question

```go
func main() {
	runtime.GOMAXPROCS(1)

	var stop atomic.Bool
	go func() {
		for !stop.Load() {
		}
	}()

	time.Sleep(10 * time.Millisecond)
	stop.Store(true)
	fmt.Println("stopped")
}
```

Predict the output. The goroutine never blocks and never calls `Gosched`. With only one P, can `main` still wake up and set `stop`?

Run it: `go run ./topics/concurrency/scheduler/09-spin-loop-is-preempted`

<details markdown="1">
<summary>Answer</summary>

```text
stopped
```

**Explanation**

- The spinning goroutine keeps the only P busy, and it never waits for anything. Before Go 1.14 this program would hang, because the runtime could only switch goroutines at function calls or blocking operations.
- Since Go 1.14 the runtime can preempt a goroutine asynchronously. When a goroutine has run for about 10 ms, the runtime interrupts it, so other goroutines can run. `main` wakes from `time.Sleep`, sets `stop`, and prints.
- The output does not depend on timing: the spinner exits once it sees the flag, and `main` always gets its turn.
- Do not rely on preemption in real code. A tight loop still holds its P until it is preempted, which delays everything else. Add `runtime.Gosched()` or a blocking call to loops that wait.

</details>
