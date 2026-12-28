# 15 — Wait for goroutines to exit

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/15-wait-for-exit) · [scheduler.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/15-wait-for-exit/scheduler.go) · [scheduler_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/15-wait-for-exit/scheduler_test.go)

## Task

In `scheduler.go`, implement:

- `WaitForExit(target int, timeout time.Duration) bool` — wait until `runtime.NumGoroutine()` is at most `target`. Return `true` as soon as it is. Return `false` if that has not happened after `timeout`.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/scheduler/15-wait-for-exit
```

The tests fail until you implement the function.

## Hints

- Record the deadline with `time.Now().Add(timeout)`.
- Loop while the count is above `target`. Inside the loop, return `false` if the deadline has passed, and otherwise wait a little.
- Use `time.Sleep(time.Millisecond)` between checks. Polling without a pause burns CPU.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- A goroutine is still counted for a short time after its function has returned, so a check right after `wg.Wait` or after a `return` can fail for no real reason. This function waits for the count to settle instead.
- The deadline stops the loop. Without it, a goroutine that never exits would make the function run forever.
- Tests use this to check for leaks: the count goes back to the baseline, or it does not.

```go
func WaitForExit(target int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for runtime.NumGoroutine() > target {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(time.Millisecond)
	}
	return true
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/scheduler/15-wait-for-exit`.

</details>
