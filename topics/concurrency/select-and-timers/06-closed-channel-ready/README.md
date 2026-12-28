# 06 — A closed channel is always ready

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/06-closed-channel-ready) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/06-closed-channel-ready/main.go)

## Question

```go
func main() {
	done := make(chan struct{})
	close(done)

	select {
	case <-done:
		fmt.Println("closed is ready")
	default:
		fmt.Println("not ready")
	}
}
```

Predict the output. Nothing was sent on `done`, but it was closed. Is a receive from a closed channel ready?

Run it: `go run ./topics/concurrency/select-and-timers/06-closed-channel-ready`

<details markdown="1">
<summary>Answer</summary>

```text
closed is ready
```

**Explanation**

- A receive from a closed channel never blocks. It returns the zero value at once, so the case is ready.
- Nothing was sent, but closing is a signal in itself. That is why `done` channels are closed rather than sent on.
- Closing is the right way to broadcast "stop" to many goroutines, because every receive sees the close, not just one.
- This is the basis of a `done` channel for cancellation: `case <-done:` fires the moment the channel is closed.

</details>
