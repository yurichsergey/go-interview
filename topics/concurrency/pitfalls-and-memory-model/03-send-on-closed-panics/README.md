# 03 — Sending on a closed channel panics

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/03-send-on-closed-panics) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/03-send-on-closed-panics/main.go)

## Question

```go
func main() {
	defer func() {
		fmt.Println("recovered:", recover())
	}()

	ch := make(chan int, 1)
	close(ch)
	ch <- 1
	fmt.Println("not reached")
}
```

Predict the output. The channel has room in its buffer, but it is closed. Does the send succeed?

Run it: `go run ./topics/concurrency/pitfalls-and-memory-model/03-send-on-closed-panics`

<details markdown="1">
<summary>Answer</summary>

```text
recovered: send on closed channel
```

**Explanation**

- Sending on a closed channel always panics, even when the buffer has room. The send is refused before the buffer is checked.
- The panic stops `main`, so `not reached` is never printed. The deferred function recovers it and prints the message.
- This is why the sender closes the channel: once it is closed, any later send is a bug. Make sure one goroutine owns the close, after all its sends are done.
- A common shutdown mistake is one goroutine closing a channel that another is still sending to. This panic is the result.

</details>
