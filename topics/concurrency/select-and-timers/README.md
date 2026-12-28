# Go Select and Timers — Exercises

20 exercises on `select`, channels as signals, timers and tickers in Go, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run` to check. The answer is in the README. Each program prints the same output on every run.
- **Implement** — fill in the stub in `timers.go`, then run `go test -race` until it passes. A test file is included, and a reference solution is in `solution.go`. The tests use timeouts, so a wrong answer fails rather than hanging.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [What Stop returns](01-timer-stop-result/) | Predict |
| 02 | [select with default does not wait](02-select-default/) | Predict |
| 03 | [A timeout case loses to a ready channel](03-after-loses-to-ready/) | Predict |
| 05 | [A ticker sends on a schedule](05-ticker-count/) | Predict |
| 06 | [A closed channel is always ready](06-closed-channel-ready/) | Predict |
| 11 | [Receive with a timeout](11-recv-within/) | Implement |
| 12 | [Take whichever channel is ready first](12-first-of-two/) | Implement |
| 13 | [Run a function on each tick](13-run-ticks/) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 04 | [A nil channel case never fires](04-nil-channel-disables-case/) | Predict |
| 07 | [Reset a stopped timer to a shorter wait](07-timer-reset-fires/) | Predict |
| 08 | [break inside select only leaves the select](08-labeled-break-select/) | Predict |
| 09 | [AfterFunc runs a function in its own goroutine](09-afterfunc-callback/) | Predict |
| 10 | [A send case in select](10-select-send-case/) | Predict |
| 16 | [Give a function a time limit](16-with-timeout/) | Implement |
| 17 | [A send with a deadline](17-send-before-deadline/) | Implement |
| 18 | [Retry on a ticker until a deadline](18-retry-until/) | Implement |
| 19 | [Stop a batch when its time budget runs out](19-run-within-budget/) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 14 | [Reset a timer without a stale value](14-reset-timer-safely/) | Implement |
| 15 | [Debounce a stream of values](15-debounce/) | Implement |
| 20 | [Merge two channels into one](20-merge-two/) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/concurrency/select-and-timers/01-timer-stop-result

# one implement exercise (fails until you fill in timers.go)
go test -race ./topics/concurrency/select-and-timers/11-recv-within

# check the reference solution for an implement exercise
go test -race -tags solution ./topics/concurrency/select-and-timers/11-recv-within

# all implement exercises against your code
go test -race ./topics/concurrency/select-and-timers/...
```
