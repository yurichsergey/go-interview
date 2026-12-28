# 11 — Receive with a timeout

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/11-recv-within) · [timers.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/11-recv-within/timers.go) · [timers_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/11-recv-within/timers_test.go)

## Task

In `timers.go`, implement `RecvWithin(ch <-chan int, d time.Duration) (int, bool)`:

- If a value arrives on `ch` within `d`, return it and `true`.
- If `d` passes first, return `0` and `false`.
- If `ch` is closed, return `0` and `false` straight away.

Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/select-and-timers/11-recv-within
```

The tests fail until you implement the function.

## Hints

- A `select` with two cases does the job: one receives from `ch`, one waits on a timer.
- `time.NewTimer(d)` creates a timer. Its `C` field is the channel that fires.
- Receiving from a closed channel returns straight away with `ok == false`, so return that value.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `select` waits for whichever case is ready first. The timer case is the limit on the wait.
- `defer timer.Stop()` releases the timer when the function returns, even if a value arrived first.
- Returning `ok` from the receive means a closed channel gives `0, false` with no extra code.

```go
func RecvWithin(ch <-chan int, d time.Duration) (int, bool) {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case v, ok := <-ch:
		return v, ok
	case <-timer.C:
		return 0, false
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/select-and-timers/11-recv-within`.

</details>
