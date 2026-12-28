# 09 — len and cap of a buffered channel

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/09-buffer-len-cap) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/09-buffer-len-cap/main.go)

## Question

```go
func main() {
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	fmt.Println(len(ch), cap(ch))
}
```

Predict the two numbers. `cap` is the buffer size. What does `len` count, and what happens to the second send if the buffer is smaller than the number of sends?

Run it: `go run ./topics/concurrency/pitfalls-and-memory-model/09-buffer-len-cap`

<details markdown="1">
<summary>Answer</summary>

```text
2 2
```

**Explanation**

- `cap` is the size of the buffer, which is `2` here.
- `len` is the number of values waiting in the buffer. Both sends fit, so `len` is `2`.
- A third send would block, because the buffer is full. The program would then hang, since nothing receives.
- `len` on a channel is a snapshot. Other goroutines can change it right after you read it, so do not use it for control flow in concurrent code.

</details>
