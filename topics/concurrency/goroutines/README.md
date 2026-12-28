# Goroutines — Exercises

20 exercises on goroutines in Go, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run`. Each program is written to give the same output on every run, so the answer is always the same.
- **Implement** — fill in the stub in `goroutines.go`, then run `go test` until it passes. A reference solution is in `solution.go`. Check your code with the race detector too: `go test -race`.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [main exit ends the program](01-main-exit-kills-goroutines/) | Predict |
| 02 | [Loop variables in goroutines](02-loop-variable-per-iteration/) | Predict |
| 03 | [The go statement evaluates its arguments at once](03-go-evaluates-arguments-now/) | Predict |
| 04 | [Ten thousand goroutines](04-atomic-many-goroutines/) | Predict |
| 05 | [Parallel sum](05-parallel-sum/) | Implement |
| 06 | [Parallel map](06-parallel-map/) | Implement |
| 07 | [Parallel vowel counts](07-parallel-vowel-counts/) | Implement |
| 08 | [For each index, in parallel](08-for-each-index/) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 09 | [A method value copies its receiver](09-receiver-evaluated-at-go/) | Predict |
| 10 | [Counting goroutines](10-counting-goroutines/) | Predict |
| 11 | [Collect results from goroutines](11-collect-results/) | Predict |
| 12 | [A panic inside a goroutine](12-recover-in-goroutine/) | Predict |
| 13 | [Goroutines that start goroutines](13-nested-goroutines/) | Predict |
| 14 | [When wg.Done runs](14-done-in-defer/) | Predict |
| 15 | [First response wins](15-first-response/) | Implement |
| 16 | [Run every task and keep each error](16-run-all-errors/) | Implement |
| 17 | [Parallel count](17-parallel-count/) | Implement |
| 18 | [Run a function safely in a goroutine](18-go-safe-recover/) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 19 | [Parallel find index](19-parallel-find-index/) | Implement |
| 20 | [First error from a group of tasks](20-first-error/) | Implement |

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
