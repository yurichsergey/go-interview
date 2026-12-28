# WaitGroup and Once — Exercises

20 exercises on `sync.WaitGroup`, `sync.Once`, `sync.OnceFunc` and `sync.OnceValue`, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run`. Each program gives the same output on every run.
- **Implement** — fill in the stub in `waitgroup.go`, then run `go test` until it passes. A reference solution is in `solution.go`. Check your code with the race detector too: `go test -race`.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [Waiting with a zero counter](01-wait-zero-counter/) | Predict |
| 02 | [A negative WaitGroup counter panics](02-negative-counter-panics/) | Predict |
| 03 | [Reusing a WaitGroup](03-reuse-after-wait/) | Predict |
| 04 | [sync.Once runs its function once](04-once-runs-once/) | Predict |
| 05 | [Wait for a list of functions](05-wait-all/) | Implement |
| 06 | [Sum each group in parallel](06-sum-groups/) | Implement |
| 07 | [A lazy value](07-lazy-value/) | Implement |
| 08 | [Wait with a timeout](08-wait-timeout/) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 09 | [Many goroutines can wait on one WaitGroup](09-many-waiters/) | Predict |
| 10 | [Done in a defer survives a panic](10-done-after-panic/) | Predict |
| 11 | [Results by index, after Wait](11-results-by-index/) | Predict |
| 12 | [sync.OnceValue caches a result](12-once-value/) | Predict |
| 13 | [sync.OnceFunc and a panic](13-oncefunc-panic/) | Predict |
| 14 | [Waiting until the counter reaches zero](14-partial-done-keeps-waiting/) | Predict |
| 15 | [Run tasks with a concurrency limit](15-run-with-limit/) | Implement |
| 16 | [A small errgroup](16-group-first-error/) | Implement |
| 17 | [Rounds of parallel work](17-run-rounds/) | Implement |
| 18 | [Count words in parallel](18-count-words/) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 19 | [Sum a tree in parallel](19-tree-sum/) | Implement |
| 20 | [A pipeline stage with several workers](20-stage-workers/) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/concurrency/waitgroup/01-wait-zero-counter

# one implement exercise (fails until you fill in waitgroup.go)
go test ./topics/concurrency/waitgroup/05-wait-all

# check the reference solution, with the race detector
go test -race -tags solution ./topics/concurrency/waitgroup/05-wait-all

# all implement exercises against your code
go test -race ./topics/concurrency/waitgroup/...
```
