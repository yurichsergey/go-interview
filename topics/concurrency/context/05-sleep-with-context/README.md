# 05 — A sleep that stops on cancel

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/05-sleep-with-context) · [context.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/05-sleep-with-context/context.go) · [context_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/05-sleep-with-context/context_test.go)

## Task

`time.Sleep` cannot be interrupted. In `context.go`, implement:

- `Sleep(ctx context.Context, d time.Duration) error` — wait for `d`. Return `nil` if the full time passed. If `ctx` is done first, return `ctx.Err()` straight away.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/context/05-sleep-with-context
```

The tests fail until you implement the function.

## Hints

- `time.NewTimer(d)` gives you a channel (`timer.C`) that receives when the time is up.
- `select` between `timer.C` and `ctx.Done()`.
- `defer timer.Stop()` releases the timer when the function returns early.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `select` waits for whichever comes first: the timer or the context. Cancellation interrupts the wait at once.
- The return value tells the caller which one happened. `nil` means the sleep finished; `ctx.Err()` says why it was cut short.
- `timer.Stop()` matters when the context wins. Without it, the timer would stay alive until its time ran out.

```go
func Sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/context/05-sleep-with-context`.

</details>
