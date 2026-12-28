# 16 — Give a function a time limit

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/16-with-timeout) · [timers.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/16-with-timeout/timers.go) · [timers_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/16-with-timeout/timers_test.go)

## Task

In `timers.go`, implement `WithTimeout(f func() int, d time.Duration) (int, error)`. It runs `f` and returns its result, unless `f` takes longer than `d`:

- If `f` returns within `d`, return its value and `nil`.
- If not, return `0` and `ErrTimeout`.

Go cannot stop a goroutine from outside, so `f` keeps running after the timeout. Its result is simply ignored. The goroutine must still finish cleanly, so the channel it sends on needs room for the value. Do not change the names or signatures.

## Run the tests

```bash
go test -race ./topics/concurrency/select-and-timers/16-with-timeout
```

The tests fail until you implement the function.

## Hints

- Start `f` in a goroutine that sends its result on a channel.
- Set up a timer, and `select` between the result channel and the timer.
- Make the result channel buffered with size 1. If nobody reads it after a timeout, the goroutine can still send and exit.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The work runs in a goroutine, so the caller can wait with a timer at the same time.
- The buffer of size 1 is what stops a leak. Without it, a late `f` would block on the send forever, because no one reads after the timeout.
- Go has no way to kill a goroutine, so a timeout only gives up waiting. Real code should pass a `context.Context` into `f`, so `f` can stop its own work.

```go
func WithTimeout(f func() int, d time.Duration) (int, error) {
	done := make(chan int, 1)
	go func() {
		done <- f()
	}()

	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case v := <-done:
		return v, nil
	case <-timer.C:
		return 0, ErrTimeout
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/select-and-timers/16-with-timeout`.

</details>
