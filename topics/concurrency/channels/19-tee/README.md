# 19 — Tee: copy a channel into two

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/19-tee) · [channels.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/19-tee/channels.go) · [channels_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/19-tee/channels_test.go)

## Task

In `channels.go`, implement:

- `Tee(in <-chan int) (<-chan int, <-chan int)` — return two channels. Every value from `in` is sent to both, in order. When `in` is closed, close both outputs.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/channels/19-tee
```

The tests fail until you implement the function.

## Hints

- One goroutine reads `in` and sends each value to the two outputs.
- Send to the first output, then to the second, for each value.
- Close both outputs with `defer`, so both are closed on every path.
- Read the two outputs from two goroutines in the test. Think about what happens if one reader waits for the other to finish first.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The tee sends each value to `a` and then to `b` before it reads the next value from `in`. So the two outputs always see the same values in the same order.
- The cost is that the tee is only as fast as its slowest reader. Both readers must be reading, or the tee blocks. A test that reads `a` to the end before it starts on `b` would deadlock: the tee is waiting for `b` to take the first value, and the test is waiting for the tee to finish.
- Both channels are closed by one goroutine, after the loop. Closing them from different places would make the second close, or a send, unsafe.

Try reading `a` completely before starting on `b`, and the program will hang. The test reads both at once for that reason.

```go
func Tee(in <-chan int) (<-chan int, <-chan int) {
	a := make(chan int)
	b := make(chan int)
	go func() {
		defer close(a)
		defer close(b)
		for v := range in {
			a <- v
			b <- v
		}
	}()
	return a, b
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/channels/19-tee`.

</details>
