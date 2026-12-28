# 14 — Reset a timer without a stale value

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/14-reset-timer-safely) · [timers.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/14-reset-timer-safely/timers.go) · [timers_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/14-reset-timer-safely/timers_test.go)

## Task

In `timers.go`, implement `ResetTimer(t *time.Timer, d time.Duration)`. After the call, `t` must fire after `d`, and no value from before the call may come out of `t.C`.

The problem: a timer that has fired puts its value in `t.C`. If you call `Reset` without reading that value, the old value is still in the channel, and a receive gets it straight away. The test sets up exactly that case.

Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/select-and-timers/14-reset-timer-safely
```

The tests fail until you implement the function.

## Hints

- `t.Stop()` returns `false` when the timer has already fired or stopped. That is the case where a value may be waiting.
- In that case, drain the channel with a non-blocking receive: `select { case <-t.C: default: }`.
- Then call `t.Reset(d)`. Stopping and draining first is the order that matters.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Stop` returns `true` only when it cancels a timer that was still pending. When it returns `false`, the timer has fired, so its value may be sitting in `C`.
- The non-blocking receive removes that value if it is there, and does nothing if the value was already read. The `default` keeps the code from waiting.
- Only after the drain is it safe to `Reset`, so the next value on `C` comes from the new wait.
- This is the standard pattern for reusing a timer. Writing `t.Reset(d)` alone is a common bug, which the first test catches.

```go
func ResetTimer(t *time.Timer, d time.Duration) {
	if !t.Stop() {
		select {
		case <-t.C:
		default:
		}
	}
	t.Reset(d)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/select-and-timers/14-reset-timer-safely`.

</details>
