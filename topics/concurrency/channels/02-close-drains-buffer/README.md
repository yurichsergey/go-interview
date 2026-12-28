# 02 — Closing a channel keeps its buffered values

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/02-close-drains-buffer) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/02-close-drains-buffer/main.go)

## Question

```go
func main() {
	ch := make(chan int, 2)
	ch <- 7
	close(ch)

	v1, ok1 := <-ch
	fmt.Println(v1, ok1)

	v2, ok2 := <-ch
	fmt.Println(v2, ok2)
}
```

Predict both lines. What does a receive from a closed, empty channel return?

Run it: `go run ./topics/concurrency/channels/02-close-drains-buffer`

<details markdown="1">
<summary>Answer</summary>

```text
7 true
0 false
```

**Explanation**

- `close` does not throw away values that are still in the buffer. The first receive gets `7`, and `ok` is `true` because it was a real value.
- After the buffer is empty, a receive from a closed channel returns the zero value immediately and `ok == false`.
- Use the two-value form (`v, ok := <-ch`) when you need to tell a real zero value from "the channel is closed".

</details>
