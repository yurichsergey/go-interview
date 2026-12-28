# 09 — A nil channel is never ready

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/09-nil-channel-in-select) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/09-nil-channel-in-select/main.go)

## Question

```go
func main() {
	var ch chan int // nil channel

	select {
	case v := <-ch:
		fmt.Println("received", v)
	default:
		fmt.Println("nil channel is never ready")
	}

	ch = make(chan int, 1)
	ch <- 5
	select {
	case v := <-ch:
		fmt.Println("received", v)
	default:
		fmt.Println("not ready")
	}
}
```

Predict both lines. What does a `select` case on a nil channel do?

Run it: `go run ./topics/concurrency/channels/09-nil-channel-in-select`

<details markdown="1">
<summary>Answer</summary>

```text
nil channel is never ready
received 5
```

**Explanation**

- A send or receive on a nil channel blocks forever. In a `select`, a case on a nil channel is never chosen, so the `default` runs here.
- This is a useful trick. Set a channel variable to `nil` when it is finished, and that case is removed from the `select` without an extra flag.
- A plain send or receive on a nil channel, outside a `select`, blocks forever and can deadlock the program.

</details>
