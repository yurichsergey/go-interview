# 03 — range stops when the channel is closed

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/03-range-until-closed) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/03-range-until-closed/main.go)

## Question

```go
func main() {
	ch := make(chan int)
	go func() {
		for i := 1; i <= 3; i++ {
			ch <- i
		}
		close(ch)
	}()

	sum := 0
	for v := range ch {
		sum += v
	}
	fmt.Println("sum:", sum)

	_, ok := <-ch
	fmt.Println("more values:", ok)
}
```

Predict both lines. Why does the loop end, and why does it not block forever?

Run it: `go run ./topics/concurrency/channels/03-range-until-closed`

<details markdown="1">
<summary>Answer</summary>

```text
sum: 6
more values: false
```

**Explanation**

- `for v := range ch` receives until the channel is closed and empty. Without the `close`, the loop would wait forever.
- Only the sender should close a channel. Closing tells the receivers that nothing more is coming.
- After the loop, the channel is closed and empty, so the receive returns `ok == false`.

</details>
