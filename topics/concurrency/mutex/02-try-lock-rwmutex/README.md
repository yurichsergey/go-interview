# 02 — TryLock and RWMutex readers

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/02-try-lock-rwmutex) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/02-try-lock-rwmutex/main.go)

## Question

```go
func main() {
	var mu sync.RWMutex

	fmt.Println(mu.TryRLock())
	fmt.Println(mu.TryRLock())
	fmt.Println(mu.TryLock())

	mu.RUnlock()
	mu.RUnlock()
	fmt.Println(mu.TryLock())
	mu.Unlock()
}
```

Predict the output, line by line. Several readers can hold a `RWMutex` at the same time. Can a writer get the lock while readers hold it?

Run it: `go run ./topics/concurrency/mutex/02-try-lock-rwmutex`

<details markdown="1">
<summary>Answer</summary>

```text
true
true
false
true
```

**Explanation**

- `TryRLock` and `TryLock` never wait. They return `true` if they got the lock, and `false` if they would have had to wait.
- Two readers can hold the lock together, so both `TryRLock` calls succeed.
- A writer needs the lock on its own. While the two readers hold it, `TryLock` returns `false`.
- After both `RUnlock` calls, nobody holds the lock, so `TryLock` succeeds, and `Unlock` releases it.
- `TryLock` is useful when you would rather skip work than wait. Avoid it as a way to poll a lock in a loop.

</details>
