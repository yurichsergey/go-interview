# 02 — Receiving from a closed channel

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/pitfalls-and-memory-model/02-closed-channel-zero) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/pitfalls-and-memory-model/02-closed-channel-zero/main.go)

## Question

```go
func main() {
	ch := make(chan int, 2)
	ch <- 5
	close(ch)

	v, ok := <-ch
	fmt.Println(v, ok)

	v, ok = <-ch
	fmt.Println(v, ok)
}
```

Predict the two lines. The buffer holds one value when the channel is closed. What does each receive return after that value is taken?

Run it: `go run ./topics/concurrency/pitfalls-and-memory-model/02-closed-channel-zero`

<details markdown="1">
<summary>Answer</summary>

```text
5 true
0 false
```

**Explanation**

- Closing a channel keeps the values already in its buffer. The first receive gets `5`, and `ok` is `true` because it was a real value.
- After the buffer is empty, a receive from a closed channel returns the zero value and `ok` as `false`. The `false` is the signal that the channel is finished.
- Use the two-value form `v, ok := <-ch` when a zero value could be real data. Plain `<-ch` cannot tell the two cases apart.
- Only the sender should close a channel. Closing it from the receiving side is a bug that is easy to write.

</details>
