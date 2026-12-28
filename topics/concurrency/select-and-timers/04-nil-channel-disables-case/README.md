# 04 — A nil channel case never fires

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/04-nil-channel-disables-case) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/04-nil-channel-disables-case/main.go)

## Question

```go
func main() {
	var in chan int
	out := make(chan int, 1)
	out <- 7

	select {
	case v := <-in:
		fmt.Println("in", v)
	case v := <-out:
		fmt.Println("out", v)
	}
}
```

Predict the output. `in` is a nil channel that was never made. Can a receive from a nil channel ever be ready?

Run it: `go run ./topics/concurrency/select-and-timers/04-nil-channel-disables-case`

<details markdown="1">
<summary>Answer</summary>

```text
out 7
```

**Explanation**

- A send or receive on a `nil` channel blocks forever, so the case for `in` is never ready.
- `out` holds `7`, so its case is ready and is chosen.
- This is the nil-channel trick: set a channel variable to `nil` inside a loop to turn off one case of a `select` without a separate flag.
- The trick is useful when a source channel is exhausted. Set it to `nil` so the loop stops reading from it, and keep reading the others.

</details>
