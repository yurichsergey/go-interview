# 04 — Closing a channel twice panics

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/04-close-twice-panics) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/04-close-twice-panics/main.go)

## Question

```go
func main() {
	defer func() {
		fmt.Println("recovered:", recover())
	}()

	ch := make(chan int)
	close(ch)
	close(ch)
	fmt.Println("not reached")
}
```

Predict the output. The channel is closed once, and then closed again. What does the second `close` do?

Run it: `go run ./topics/concurrency/pitfalls-and-memory-model/04-close-twice-panics`

<details markdown="1">
<summary>Answer</summary>

```text
recovered: close of closed channel
```

**Explanation**

- A second `close` panics with `close of closed channel`. Closing a channel twice is never allowed.
- The panic happens before `not reached` could print. The deferred function recovers it.
- This matters when several goroutines might close the same channel, such as two error paths. Use `sync.Once` so the close runs exactly once, or give the close to one owner.
- Exercise 14 of this chapter wraps `close` so a double close becomes an error instead of a panic.

</details>
