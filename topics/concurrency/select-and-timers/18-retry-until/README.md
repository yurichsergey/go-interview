# 18 — Retry on a ticker until a deadline

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/18-retry-until) · [timers.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/18-retry-until/timers.go) · [timers_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/18-retry-until/timers_test.go)

## Task

In `timers.go`, implement `RetryUntil(d time.Duration, attempt func() bool) bool`:

- Call `attempt` straight away.
- If it returns `true`, return `true`.
- Otherwise wait about a millisecond, and call it again.
- Stop after `d` has passed, and return `false`.

The test expects `attempt` to be called exactly three times when it succeeds on the third call, so do not call it an extra time. Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/select-and-timers/18-retry-until
```

The tests fail until you implement the function.

## Hints

- Two timers do the work: one for the overall deadline, one as a ticker for the pauses between attempts.
- Call `attempt` first, then wait on a `select` between the deadline and the next tick.
- Stop both timers when the function returns.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The first attempt happens immediately, and the ticker spaces out the rest. The deadline ends the loop even if attempts are still failing.
- The `select` in the loop waits for either the deadline or the next tick. When the deadline wins, the function returns `false` without another attempt.
- Both timers are stopped with `defer`, so nothing keeps running after the function returns.
- Real retries usually wait longer between attempts and back off. This version shows the timing structure with a fixed one-millisecond gap.

```go
func RetryUntil(d time.Duration, attempt func() bool) bool {
	deadline := time.NewTimer(d)
	defer deadline.Stop()
	tick := time.NewTicker(time.Millisecond)
	defer tick.Stop()

	for {
		if attempt() {
			return true
		}
		select {
		case <-deadline.C:
			return false
		case <-tick.C:
		}
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/select-and-timers/18-retry-until`.

</details>
