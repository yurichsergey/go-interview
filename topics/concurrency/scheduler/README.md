# Scheduler — Exercises

20 exercises on how the Go scheduler runs goroutines, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

The scheduler's exact choices (which P runs which goroutine, when a goroutine is preempted) depend on the machine and the run. So the predict exercises here only use programs whose output is fixed by the code itself: channels, WaitGroups, and properties that always hold, such as "a spinning loop is preempted". Read each answer's explanation for the part of the scheduler it shows.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run`. Each program gives the same output on every run.
- **Implement** — fill in the stub in `scheduler.go`, then run `go test` until it passes. A reference solution is in `solution.go`. Check your code with the race detector too: `go test -race`.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [Setting GOMAXPROCS](01-gomaxprocs-set-and-read/README.md) | Predict |
| 02 | [A parked goroutine does not block the others](02-blocked-goroutine-does-not-block/README.md) | Predict |
| 03 | [Gosched does not change the result](03-gosched-keeps-results/README.md) | Predict |
| 04 | [Goexit runs the deferred calls](04-goexit-runs-defers/README.md) | Predict |
| 05 | [Run with a set GOMAXPROCS](05-run-with-procs/README.md) | Implement |
| 06 | [For each item, in chunks](06-for-each-chunk/README.md) | Implement |
| 07 | [Wait for a flag](07-wait-flag/README.md) | Implement |
| 08 | [Take turns](08-take-turns/README.md) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 09 | [A spinning loop is preempted](09-spin-loop-is-preempted/README.md) | Predict |
| 10 | [Exiting is not instant](10-exit-is-asynchronous/README.md) | Predict |
| 11 | [A deep recursion in a goroutine](11-deep-stack-in-goroutine/README.md) | Predict |
| 12 | [Leaked goroutines are counted](12-leaked-goroutines-are-counted/README.md) | Predict |
| 13 | [Handoff between goroutines](13-handoff-between-goroutines/README.md) | Predict |
| 14 | [Run a function and report if it finished](14-run-completed/README.md) | Implement |
| 15 | [Wait for goroutines to exit](15-wait-for-exit/README.md) | Implement |
| 16 | [Run every task at once](16-run-all-tasks/README.md) | Implement |
| 17 | [A sharded counter](17-sharded-counter/README.md) | Implement |
| 18 | [A spin lock](18-spin-lock/README.md) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 19 | [Deadlock](19-deadlock-is-detected/README.md) | Predict |
| 20 | [A round-robin scheduler](20-round-robin/README.md) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/concurrency/scheduler/01-gomaxprocs-set-and-read

# one implement exercise (fails until you fill in scheduler.go)
go test ./topics/concurrency/scheduler/05-run-with-procs

# check the reference solution, with the race detector
go test -race -tags solution ./topics/concurrency/scheduler/05-run-with-procs

# all implement exercises against your code
go test -race ./topics/concurrency/scheduler/...
```
