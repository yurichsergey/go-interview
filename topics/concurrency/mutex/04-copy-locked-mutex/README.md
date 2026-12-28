# 04 — Copying a locked mutex

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/mutex/04-copy-locked-mutex) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/mutex/04-copy-locked-mutex/main.go)

## Question

```go
type counter struct {
	mu sync.Mutex
	n  int
}

func main() {
	var c counter
	c.mu.Lock()
	copied := c // copies the locked state too

	fmt.Println(copied.mu.TryLock())
	c.mu.Unlock()
	fmt.Println(c.mu.TryLock())
}
```

Predict the output. What state does the copy start in? Can anyone unlock the copy?

Run it: `go run ./topics/concurrency/mutex/04-copy-locked-mutex`

<details markdown="1">
<summary>Answer</summary>

```text
false
true
```

**Explanation**

- A `sync.Mutex` is a plain value. Copying a struct copies its mutex state too. `copied` starts out locked, because `c` was locked when it was copied.
- Nobody can unlock `copied`. It is a separate mutex, and `c.mu.Unlock()` only affects `c`. So `copied.mu.TryLock()` returns `false`, and it would stay locked for the life of the program.
- Passing a struct that contains a mutex by value is a bug for the same reason. The copy has its own lock, so it protects nothing that the original protects.
- `go vet` reports this as `copylocks`. `go run` does not run `vet`, which is why this program runs without a message.
- Always pass a pointer to a value that holds a mutex, such as `*counter`.

</details>
