# 04 — Sending on a closed channel

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/04-send-on-closed-panics) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/04-send-on-closed-panics/main.go)

## Question

```go
func trySend(ch chan<- int, v int) (err any) {
	defer func() {
		err = recover()
	}()
	ch <- v
	return nil
}

func main() {
	ch := make(chan int, 1)
	fmt.Println("first:", trySend(ch, 1))

	close(ch)
	fmt.Println("second:", trySend(ch, 2))
}
```

Predict both lines. What happens to the send, and what does `recover` return?

Run it: `go run ./topics/concurrency/channels/04-send-on-closed-panics`

<details markdown="1">
<summary>Answer</summary>

```text
first: <nil>
second: send on closed channel
```

**Explanation**

- The first send succeeds, so `trySend` returns `nil`.
- A send on a closed channel always panics. Here the panic is caught by the `recover` in `trySend`, and its value is returned as `err`.
- Without the `recover`, the program would crash. Closing a channel is the sender's job, and a sender must know that nothing else will send after the close.

</details>
