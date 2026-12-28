# 05 — Generate a sequence

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/05-generate) · [channels.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/05-generate/channels.go) · [channels_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/05-generate/channels_test.go)

## Task

In `channels.go`, implement:

- `Generate(n int) <-chan int` — return a channel that sends `0, 1, ..., n-1` in order, then closes it. For `n <= 0`, send nothing and close the channel at once.

Start the sending in a goroutine, so `Generate` returns straight away. Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/channels/05-generate
```

The tests fail until you implement the function.

## Hints

- A goroutine can send in a loop and close the channel with `defer close(out)`.
- `for i := range n` covers `0..n-1`, and it does nothing when `n <= 0`.
- The channel must be closed on every path, or the reader's `range` never ends.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The goroutine owns the channel and is the only sender, so it is also the one that closes it.
- `defer close(out)` closes the channel when the loop ends, including when `n <= 0` and the loop does not run.
- Returning the channel before the goroutine sends means the caller can start reading at once. This is the basic "generator" pattern.

```go
func Generate(n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := range n {
			out <- i
		}
	}()
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/channels/05-generate`.

</details>
