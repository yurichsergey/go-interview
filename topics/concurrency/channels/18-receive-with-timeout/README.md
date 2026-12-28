# 18 — Receive with a timeout

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/channels/18-receive-with-timeout) · [channels.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/18-receive-with-timeout/channels.go) · [channels_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/channels/18-receive-with-timeout/channels_test.go)

## Task

In `channels.go`, implement:

- `RecvWithTimeout(ch <-chan int, d time.Duration) (int, bool)` — wait up to `d` for a value from `ch`. Return the value and `true` if one arrives in time. Return `0` and `false` if the time runs out, or if `ch` is closed.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/channels/18-receive-with-timeout
```

The tests fail until you implement the function.

## Hints

- `select` with two cases: the receive from `ch`, and a timer's channel.
- `time.NewTimer(d)` has a field `C`, which receives once the time is up. Use `defer timer.Stop()` so the timer is released when the function returns.
- The two-value receive `v, ok := <-ch` tells you when the channel is closed.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `select` waits for whichever case happens first: a value from `ch`, or the timer firing.
- A closed channel is ready immediately, and its receive returns `ok == false`. The function returns that as `(0, false)`, the same as a timeout.
- `timer.Stop()` releases the timer when the value came from `ch` first. Otherwise the timer would stay alive until it fired.
- `time.After(d)` also works, but it cannot be stopped, so with a long timeout it keeps its resources until the time runs out. Using `NewTimer` with `Stop` avoids that.

```go
func RecvWithTimeout(ch <-chan int, d time.Duration) (int, bool) {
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

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/channels/18-receive-with-timeout`.

</details>
