# 19 — Lock-order inversion

**Difficulty:** Hard · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/19-lock-order-inversion) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/19-lock-order-inversion/main.go)

## Question

```go
func main() {
	var a, b sync.Mutex
	gotA := make(chan struct{})
	gotB := make(chan struct{})

	go func() {
		a.Lock()
		close(gotA)
		<-gotB
		b.Lock()
		fmt.Println("first worker done")
		b.Unlock()
		a.Unlock()
	}()

	go func() {
		b.Lock()
		close(gotB)
		<-gotA
		a.Lock()
		fmt.Println("second worker done")
		a.Unlock()
		b.Unlock()
	}()

	<-gotA
	<-gotB
	fmt.Println("each worker holds one lock")
}
```

Predict every line the program prints. The two workers take the locks `a` and `b` in opposite orders. Can either worker finish?

Run it: `go run ./topics/concurrency/mutex/19-lock-order-inversion`

<details markdown="1">
<summary>Answer</summary>

```text
each worker holds one lock
```

**Explanation**

- The first worker holds `a` and waits to get `b`. The second worker holds `b` and waits to get `a`. Neither can release its lock first, so neither can finish. This is a deadlock.
- `main` waits until both workers have their first lock (`gotA` and `gotB` are closed). It then prints, and returns. The program ends while both workers are still blocked, so the `done` lines never print.
- If `main` had waited for a worker to finish, the runtime would detect that every goroutine is blocked and stop the program with `all goroutines are asleep - deadlock!`.
- The fix is a single global lock order. If both workers took `a` before `b`, one of them would wait for the other to release, and both would finish. Lock order inversion is one of the most common deadlocks, and it appears only under some timings, so tests often miss it.

</details>
