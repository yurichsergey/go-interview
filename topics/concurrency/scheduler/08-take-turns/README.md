# 08 — Take turns

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/scheduler/08-take-turns) · [scheduler.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/08-take-turns/scheduler.go) · [scheduler_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/scheduler/08-take-turns/scheduler_test.go)

## Task

In `scheduler.go`, implement:

- `TakeTurns(rounds int) []string` — run two goroutines, "ping" and "pong", that take turns. In each round, ping goes first, then pong. The function returns a list with one entry per turn: `"ping 1"`, `"pong 1"`, `"ping 2"`, `"pong 2"`, and so on, for `rounds` rounds. Ping must not start round `k+1` until pong has finished round `k`. `TakeTurns(0)` returns an empty result.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/scheduler/08-take-turns
```

The tests fail until you implement the function.

## Hints

- Pass a "ball" from ping to pong on one channel, and an "ack" from pong back to ping on another.
- Ping appends its entry, sends the ball, and then waits for the ack. Pong waits for the ball, appends its entry, and sends the ack.
- Only the goroutine that has the turn writes to the list. The channels order those writes, so the list needs no lock.
- Wait for ping to finish before you return the list.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each channel operation is a handoff. Ping cannot send round `k+1` until pong has received the ball and sent its ack, so the entries always alternate.
- The writes to `out` also happen in that order. Each write comes before a send, and the matching receive comes before the next write, so the race detector sees no race.
- The ping goroutine closes `done` when it finishes, after the last ack. Reading `out` after `<-done` is then safe.

```go
func TakeTurns(rounds int) []string {
	var out []string
	ball := make(chan int)
	ack := make(chan struct{})
	done := make(chan struct{})

	go func() {
		for range rounds {
			n := <-ball
			out = append(out, fmt.Sprintf("pong %d", n))
			ack <- struct{}{}
		}
	}()
	go func() {
		defer close(done)
		for i := 1; i <= rounds; i++ {
			out = append(out, fmt.Sprintf("ping %d", i))
			ball <- i
			<-ack
		}
	}()

	<-done
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/scheduler/08-take-turns`.

</details>
