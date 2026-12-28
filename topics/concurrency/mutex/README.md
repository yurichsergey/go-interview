# Mutex — Exercises

20 exercises on locks and atomic operations in Go, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

Several exercises show a bug on purpose, such as copying a locked mutex or unlocking one that is not locked. Predict what happens before you run the program. The race detector (`go test -race`) finds data races, and `go vet` finds many lock mistakes, such as copying a lock value.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run`. Each program gives the same output on every run.
- **Implement** — fill in the stub in `mutex.go`, then run `go test` until it passes. A reference solution is in `solution.go`. Check your code with the race detector too: `go test -race`.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [Many goroutines, one mutex](01-mutex-exact-count/README.md) | Predict |
| 02 | [TryLock and RWMutex readers](02-try-lock-rwmutex/README.md) | Predict |
| 03 | [Atomic counter operations](03-atomic-counter-ops/README.md) | Predict |
| 04 | [Copying a locked mutex](04-copy-locked-mutex/README.md) | Predict |
| 05 | [A counter with a mutex](05-mutex-counter/README.md) | Implement |
| 06 | [Run only if the lock is free](06-try-with-lock/README.md) | Implement |
| 07 | [Replace a config with an atomic pointer](07-atomic-config-pointer/README.md) | Implement |
| 08 | [A read-mostly config store](08-config-store/README.md) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 09 | [Unlock with defer, even on panic](09-defer-unlock-on-panic/README.md) | Predict |
| 10 | [Unlocking an unlocked mutex is fatal](10-unlock-unlocked-is-fatal/README.md) | Predict |
| 11 | [Waiting on a sync.Cond](11-sync-cond-wait/README.md) | Predict |
| 12 | [atomic.Value keeps one type](12-atomic-value-type-mismatch/README.md) | Predict |
| 13 | [sync.Pool calls New when empty](13-pool-calls-new/README.md) | Predict |
| 14 | [Atomic maximum](14-atomic-max/README.md) | Implement |
| 15 | [A buffer pool](15-buffer-pool/README.md) | Implement |
| 16 | [A token-bucket rate limiter](16-rate-limiter/README.md) | Implement |
| 17 | [A cache that computes each key once](17-memo-cache/README.md) | Implement |
| 18 | [Transfer without deadlock](18-transfer-lock-order/README.md) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 19 | [Lock-order inversion](19-lock-order-inversion/README.md) | Predict |
| 20 | [A bounded queue](20-bounded-queue/README.md) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/concurrency/mutex/01-mutex-exact-count

# one implement exercise (fails until you fill in mutex.go)
go test ./topics/concurrency/mutex/05-mutex-counter

# check the reference solution, with the race detector
go test -race -tags solution ./topics/concurrency/mutex/05-mutex-counter

# all implement exercises against your code
go test -race ./topics/concurrency/mutex/...
```
