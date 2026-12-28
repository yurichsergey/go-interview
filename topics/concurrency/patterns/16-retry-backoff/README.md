# 16 — Retry with exponential backoff

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/16-retry-backoff) · [patterns.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/16-retry-backoff/patterns.go) · [patterns_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/16-retry-backoff/patterns_test.go)

## Task

In `patterns.go`, implement `RetryBackoff(attempts int, base time.Duration, f func() error) error`. It calls `f` until it succeeds, waiting longer between tries:

- Call `f`. If it returns `nil`, return `nil` at once.
- After the first failure, wait `base`. After the second, wait `2*base`. After the third, wait `4*base`, and so on, doubling each time.
- Do not wait after the last attempt, because nothing comes after it.
- `attempts` of `0` or less means one call.
- If every attempt fails, return the error from the last call.

Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/patterns/16-retry-backoff
```

The tests fail until you implement the function. The wait test checks that the gap grows, so it does not pass by chance.

## Hints

- Keep the current wait in a variable. Start it at `base`, and double it after each sleep.
- Put the sleep after a failed call, and only when more attempts are left. The condition `i < attempts-1` does that.
- `time.Sleep(wait)` pauses the current goroutine.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The wait doubles after each failure, so a failing service gets more room to recover. This is exponential backoff.
- No sleep follows the last attempt. Waiting there would only delay the error without any chance of success.
- Real systems often add random jitter to the wait, so many clients do not retry in lock step. This version leaves jitter out to keep the test exact.

```go
func RetryBackoff(attempts int, base time.Duration, f func() error) error {
	if attempts < 1 {
		attempts = 1
	}
	wait := base
	var err error
	for i := range attempts {
		if err = f(); err == nil {
			return nil
		}
		if i < attempts-1 {
			time.Sleep(wait)
			wait *= 2
		}
	}
	return err
}
```

The same code is in `solution.go`. Check it with `go test -race -tags solution ./topics/concurrency/patterns/16-retry-backoff`.

</details>
