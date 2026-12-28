# 15 — A pipeline stage

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/15-square-stage) · [channels.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/15-square-stage/channels.go) · [channels_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/15-square-stage/channels_test.go)

## Task

A pipeline is a chain of stages. Each stage reads from one channel and writes to the next. In `channels.go`, implement:

- `Square(in <-chan int) <-chan int` — return a channel that sends the square of each value from `in`, in the same order. Close the returned channel when `in` is closed.

The stage must run in a goroutine, so the caller gets the channel back straight away. Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/channels/15-square-stage
```

The tests fail until you implement the function.

## Hints

- This is the same shape as `generate` in exercise 13, but it reads from `in` instead of a list.
- `for v := range in` reads until `in` is closed.
- Close the output with `defer close(out)`. If you forget, the reader of the output waits forever.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- A stage owns its output channel. It is the only sender, so it closes the output when its input has ended.
- The order is kept, because a channel delivers values in the order they were sent.
- Stages compose. `Square(Square(gen))` is valid, because each stage takes `<-chan int` and returns `<-chan int`.

```go
func Square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for v := range in {
			out <- v * v
		}
	}()
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/channels/15-square-stage`.

</details>
