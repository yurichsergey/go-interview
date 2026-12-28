# 17 — A send with a deadline

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/select-and-timers/17-send-before-deadline) · [timers.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/17-send-before-deadline/timers.go) · [timers_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/select-and-timers/17-send-before-deadline/timers_test.go)

## Task

In `timers.go`, implement `SendBefore(ch chan<- int, v int, d time.Duration) bool`. It tries to send `v` on `ch`, and waits at most `d`:

- If the send succeeds in time, return `true`.
- If the deadline passes first, return `false`, and the value is not sent.

Do not change the name or signature.

## Run the tests

```bash
go test -race ./topics/concurrency/select-and-timers/17-send-before-deadline
```

The tests fail until you implement the function.

## Hints

- A send can be a `select` case, just like a receive. `case ch <- v:` is ready when the channel can take the value.
- Put a timer in another case, and return `false` when it fires.
- A buffered channel with room is ready at once. An unbuffered channel needs a receiver.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The send case and the timer case compete. Whichever is ready first decides the answer.
- If the send wins, the value is sent and the function returns `true`. The timer is stopped on the way out.
- This is the pattern for a producer that should give up when the consumer is too slow, instead of blocking forever.

```go
func SendBefore(ch chan<- int, v int, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case ch <- v:
		return true
	case <-timer.C:
		return false
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/select-and-timers/17-send-before-deadline`.

</details>
