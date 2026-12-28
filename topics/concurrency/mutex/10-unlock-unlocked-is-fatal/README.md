# 10 — Unlocking an unlocked mutex is fatal

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/10-unlock-unlocked-is-fatal) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/10-unlock-unlocked-is-fatal/main.go)

## Question

```go
func main() {
	defer func() { fmt.Println("recovered:", recover()) }()

	var mu sync.Mutex
	fmt.Println("before")
	mu.Unlock()
	fmt.Println("after")
}
```

Predict what the program prints to standard output, and what happens to the program. The `defer` calls `recover`. Does it catch the problem?

Run it: `go run ./topics/concurrency/mutex/10-unlock-unlocked-is-fatal`

<details markdown="1">
<summary>Answer</summary>

```text
before
fatal error: sync: unlock of unlocked mutex

goroutine 1 [running]:
...
exit status 2
```

**Explanation**

- `Unlock` on a mutex that is not locked is a bug, and the runtime treats it as a fatal error, not a panic.
- `recover` only stops panics. A fatal error ends the program at once, so the deferred `recover` never runs, and `recovered:` is not printed. The line `after` is not reached either.
- The message is printed to standard error, followed by a goroutine dump. Standard output shows only `before`.
- This is why an unlock must always match a lock. Use `defer mu.Unlock()` right after `mu.Lock()`, so the pair is always written together.

</details>
