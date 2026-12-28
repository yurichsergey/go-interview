# Context — Exercises

20 exercises on `context` in Go, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run`. Each program gives the same output on every run.
- **Implement** — fill in the stub in `context.go`, then run `go test` until it passes. A reference solution is in `solution.go`. Check your code with the race detector too: `go test -race`.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [The background context](01-background-no-deadline/README.md) | Predict |
| 02 | [What cancel does](02-cancel-err/README.md) | Predict |
| 03 | [Cancellation flows down the tree](03-cancel-propagates-down/README.md) | Predict |
| 04 | [Cancelling a child leaves the parent alone](04-child-cancel-leaves-parent/README.md) | Predict |
| 05 | [A sleep that stops on cancel](05-sleep-with-context/README.md) | Implement |
| 06 | [Check for cancellation without waiting](06-is-done/README.md) | Implement |
| 07 | [Count values until cancelled](07-count-until-done/README.md) | Implement |
| 08 | [Store the user in a context](08-user-context/README.md) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 09 | [A deadline that has already passed](09-expired-deadline/README.md) | Predict |
| 10 | [Context keys are compared by type](10-value-keys-by-type/README.md) | Predict |
| 11 | [Why a context was cancelled](11-cause/README.md) | Predict |
| 12 | [context.AfterFunc](12-afterfunc/README.md) | Predict |
| 13 | [A cancelled context wins over default](13-cancelled-before-loop/README.md) | Predict |
| 14 | [WithoutCancel keeps values but not cancellation](14-without-cancel/README.md) | Predict |
| 15 | [A producer that stops on cancel](15-producer/README.md) | Implement |
| 16 | [Retry until cancelled](16-retry/README.md) | Implement |
| 17 | [Give a function a time limit](17-with-timeout-result/README.md) | Implement |
| 18 | [A cancel function that gives a reason](18-cancel-with-reason/README.md) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 19 | [Gather with cancel on the first error](19-gather-cancel-on-error/README.md) | Implement |
| 20 | [A worker pool that stops on cancel](20-worker-pool/README.md) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/concurrency/context/01-background-no-deadline

# one implement exercise (fails until you fill in context.go)
go test ./topics/concurrency/context/05-sleep-with-context

# check the reference solution, with the race detector
go test -race -tags solution ./topics/concurrency/context/05-sleep-with-context

# all implement exercises against your code
go test -race ./topics/concurrency/context/...
```
