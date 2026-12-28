# Goroutines — Exercises

20 exercises on goroutines in Go, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run`. Each program is written to give the same output on every run, so the answer is always the same.
- **Implement** — fill in the stub in `goroutines.go`, then run `go test` until it passes. A reference solution is in `solution.go`. Check your code with the race detector too: `go test -race`.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [main exit ends the program](01-main-exit-kills-goroutines/README.md) | Predict |
| 02 | [Loop variables in goroutines](02-loop-variable-per-iteration/README.md) | Predict |
| 03 | [The go statement evaluates its arguments at once](03-go-evaluates-arguments-now/README.md) | Predict |
| 04 | [Ten thousand goroutines](04-atomic-many-goroutines/README.md) | Predict |
| 05 | [Parallel sum](05-parallel-sum/README.md) | Implement |
| 06 | [Parallel map](06-parallel-map/README.md) | Implement |
| 07 | [Parallel vowel counts](07-parallel-vowel-counts/README.md) | Implement |
| 08 | [For each index, in parallel](08-for-each-index/README.md) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 09 | [A method value copies its receiver](09-receiver-evaluated-at-go/README.md) | Predict |
| 10 | [Counting goroutines](10-counting-goroutines/README.md) | Predict |
| 11 | [Collect results from goroutines](11-collect-results/README.md) | Predict |
| 12 | [A panic inside a goroutine](12-recover-in-goroutine/README.md) | Predict |
| 13 | [Goroutines that start goroutines](13-nested-goroutines/README.md) | Predict |
| 14 | [When wg.Done runs](14-done-in-defer/README.md) | Predict |
| 15 | [First response wins](15-first-response/README.md) | Implement |
| 16 | [Run every task and keep each error](16-run-all-errors/README.md) | Implement |
| 17 | [Parallel count](17-parallel-count/README.md) | Implement |
| 18 | [Run a function safely in a goroutine](18-go-safe-recover/README.md) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 19 | [Parallel find index](19-parallel-find-index/README.md) | Implement |
| 20 | [First error from a group of tasks](20-first-error/README.md) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/concurrency/goroutines/01-main-exit-kills-goroutines

# one implement exercise (fails until you fill in goroutines.go)
go test ./topics/concurrency/goroutines/05-parallel-sum

# check the reference solution, with the race detector
go test -race -tags solution ./topics/concurrency/goroutines/05-parallel-sum

# all implement exercises against your code
go test -race ./topics/concurrency/goroutines/...
```
