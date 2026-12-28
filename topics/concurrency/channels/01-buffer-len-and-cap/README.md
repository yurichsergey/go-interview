# 01 — len and cap of a buffered channel

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/01-buffer-len-and-cap) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/01-buffer-len-and-cap/main.go)

## Question

```go
func main() {
	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	fmt.Println(len(ch), cap(ch))

	<-ch
	fmt.Println(len(ch), cap(ch))
}
```

Predict both lines. Which number changes, and which one never does?

Run it: `go run ./topics/concurrency/channels/01-buffer-len-and-cap`

<details markdown="1">
<summary>Answer</summary>

```text
2 3
1 3
```

**Explanation**

- `cap` is the buffer size given to `make`. It never changes.
- `len` is the number of values waiting in the buffer. It goes up with each send and down with each receive.
- These are only snapshots. In concurrent code the value can change right after you read it, so do not use `len` to decide whether a send or receive will block.

</details>
