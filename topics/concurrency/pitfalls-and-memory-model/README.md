# Go Concurrency Pitfalls and the Memory Model — Exercises

20 exercises on the rules that trip up concurrent Go code: the happens-before ordering, closed and nil channels, deadlocks, goroutine leaks, `sync.Once` and the race detector. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run` to check. The answer is in the README. Programs that crash print the runtime message, and the answer shows its first line.
- **Implement** — fill in the stub in `pitfalls.go`, then run `go test -race` until it passes. A test file is included, and a reference solution is in `solution.go`.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 02 | [Receiving from a closed channel](02-closed-channel-zero/README.md) | Predict |
| 03 | [Sending on a closed channel panics](03-send-on-closed-panics/README.md) | Predict |
| 04 | [Closing a channel twice panics](04-close-twice-panics/README.md) | Predict |
| 08 | [range reads a closed channel to the end](08-range-drains-closed/README.md) | Predict |
| 09 | [len and cap of a buffered channel](09-buffer-len-cap/README.md) | Predict |
| 11 | [Write each result to its own slot](11-parallel-squares/README.md) | Implement |
| 12 | [A counter that many goroutines increment](12-atomic-count/README.md) | Implement |
| 13 | [A send that never blocks](13-try-send/README.md) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 01 | [A channel send happens before the receive completes](01-happens-before-channel/README.md) | Predict |
| 05 | [A receive from a nil channel blocks forever](05-nil-channel-deadlock/README.md) | Predict |
| 06 | [A goroutine that never returns is still counted](06-goroutine-count/README.md) | Predict |
| 07 | [A WaitGroup makes the goroutine's writes visible](07-waitgroup-happens-before/README.md) | Predict |
| 14 | [Close a channel without panicking](14-safe-close/README.md) | Implement |
| 16 | [Pass loop values into a goroutine](16-run-indexed/README.md) | Implement |
| 17 | [Hand a result back on a channel](17-handoff-channel/README.md) | Implement |
| 18 | [Limit how many goroutines run at once](18-bounded-parallel-for/README.md) | Implement |
| 19 | [A counter map that is safe to share](19-safe-counter-map/README.md) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 10 | [sync.Once does not retry after a panic](10-once-panic-once/README.md) | Predict |
| 15 | [Race several functions without leaking goroutines](15-first-value-no-leak/README.md) | Implement |
| 20 | [Read until the input ends or a stop signal arrives](20-collect-until-stop/README.md) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/concurrency/pitfalls-and-memory-model/01-happens-before-channel

# one implement exercise (fails until you fill in pitfalls.go)
go test -race ./topics/concurrency/pitfalls-and-memory-model/11-parallel-squares

# check the reference solution for an implement exercise
go test -race -tags solution ./topics/concurrency/pitfalls-and-memory-model/11-parallel-squares

# all implement exercises against your code
go test -race ./topics/concurrency/pitfalls-and-memory-model/...
```
