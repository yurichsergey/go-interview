# 08 — Wait with a timeout

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/08-wait-timeout) · [waitgroup.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/08-wait-timeout/waitgroup.go) · [waitgroup_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/08-wait-timeout/waitgroup_test.go)

## Task

`WaitGroup.Wait` has no timeout. In `waitgroup.go`, implement:

- `WaitTimeout(wg *sync.WaitGroup, d time.Duration) bool` — wait for the WaitGroup to reach zero, for at most `d`. Return `true` if it finished in time, and `false` if the time ran out first.

Do not change the signature. Read the doc comment: the goroutine that does the waiting cannot be stopped, so it may stay after a timeout.

## Run the tests

```bash
go test ./topics/concurrency/waitgroup/08-wait-timeout
```

The tests fail until you implement the function.

## Hints

- Move the blocking `wg.Wait()` into a goroutine. That goroutine closes a channel when the wait ends.
- In the caller, `select` between that channel and a timer.
- `time.NewTimer` plus `defer timer.Stop()` releases the timer when the function returns.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Wait` itself blocks, so it runs in a goroutine. The goroutine closes `done` when it returns.
- The `select` waits for whichever happens first: `done` closing (the WaitGroup finished) or the timer firing.
- After a timeout, the goroutine is still blocked in `Wait`. It returns once the counter reaches zero, so it is not a permanent leak, but the function cannot cancel it. A context (next chapter) is the usual way to stop waiting early.

```go
func WaitTimeout(wg *sync.WaitGroup, d time.Duration) bool {
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-done:
		return true
	case <-timer.C:
		return false
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/waitgroup/08-wait-timeout`.

</details>
