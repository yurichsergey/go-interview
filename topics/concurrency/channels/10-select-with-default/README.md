# 10 — A non-blocking send

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/10-select-with-default) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/10-select-with-default/main.go)

## Question

```go
func main() {
	ch := make(chan string, 1)

	for i := range 2 {
		select {
		case ch <- fmt.Sprint("msg", i):
			fmt.Println("sent", i)
		default:
			fmt.Println("buffer full, dropped", i)
		}
	}

	fmt.Println("in buffer:", <-ch)
}
```

Predict every line the program prints. Why is the second message dropped?

Run it: `go run ./topics/concurrency/channels/10-select-with-default`

<details markdown="1">
<summary>Answer</summary>

```text
sent 0
buffer full, dropped 1
in buffer: msg0
```

**Explanation**

- The buffer holds one value. The first `select` can send, so it does. The second cannot, because the buffer is full.
- With a `default` case, `select` does not block. It runs `default` when no other case is ready.
- This pattern drops values when the receiver is slow. Use it when losing a value is acceptable, such as metrics or log messages. Otherwise, block with a plain send.

</details>
