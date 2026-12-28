# 09 — Unlock with defer, even on panic

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/09-defer-unlock-on-panic) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/09-defer-unlock-on-panic/main.go)

## Question

```go
func update(mu *sync.Mutex, v *int) {
	mu.Lock()
	defer mu.Unlock()
	*v++
	panic("boom")
}

func main() {
	var mu sync.Mutex
	n := 0

	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		update(&mu, &n)
	}()

	mu.Lock()
	fmt.Println("locked again, n =", n)
	mu.Unlock()
}
```

Predict every line the program prints. `update` panics while it holds the lock. Is the lock still held when `main` tries to take it?

Run it: `go run ./topics/concurrency/mutex/09-defer-unlock-on-panic`

<details markdown="1">
<summary>Answer</summary>

```text
recovered: boom
locked again, n = 1
```

**Explanation**

- The panic starts unwinding `update`, and the deferred `mu.Unlock()` runs on the way out, before the panic reaches `main`. So the lock is free again.
- `*v++` ran before the panic, so `n` is 1.
- Without the `defer`, the `Lock` in `main` would block forever. Calling `Lock` on a held mutex from another goroutine is a deadlock, and the program would stop with `all goroutines are asleep`.
- This is the reason to unlock with `defer` right after `Lock`: every exit path, including a panic, releases the lock.

</details>
