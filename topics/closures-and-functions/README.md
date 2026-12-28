# Go Closures and Functions — Exercises

20 exercises on functions, closures, variadic parameters and initialisation in Go, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run` to check. The answer is in the README.
- **Implement** — fill in the stub in `closures.go`, then run `go test` until it passes. A reference solution is in `solution.go`.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [Each closure keeps its own variable](01-closure-counter/README.md) | Predict |
| 02 | [A closure in a loop, with Go 1.22](02-loop-closure-per-iteration/README.md) | Predict |
| 03 | [A variable declared outside the loop is shared](03-shared-loop-variable/README.md) | Predict |
| 04 | [Calling a nil function value](04-nil-func-call/README.md) | Predict |
| 06 | [A variadic parameter with no arguments is nil](06-variadic-nil-vs-empty/README.md) | Predict |
| 11 | [Repeat a function with a closure](11-repeat-func/README.md) | Implement |
| 13 | [A counter that remembers its state](13-counter-generator/README.md) | Implement |
| 16 | [A variadic function with a required argument](16-min-variadic/README.md) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 05 | [Passing a slice with ... shares its array](05-variadic-shares-slice/README.md) | Predict |
| 07 | [Method expressions turn methods into functions](07-method-expression/README.md) | Predict |
| 08 | [The order of package initialisation](08-init-order/README.md) | Predict |
| 10 | [A map of functions as a dispatch table](10-func-map-dispatch/README.md) | Predict |
| 12 | [Compose functions in order](12-compose/README.md) | Implement |
| 14 | [Run a function only once](14-once-func/README.md) | Implement |
| 15 | [Memoize with a closure](15-memoize-int/README.md) | Implement |
| 18 | [Map and Filter with function parameters](18-map-filter-funcs/README.md) | Implement |
| 19 | [Retry a function that can fail](19-retry/README.md) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 09 | [Counting calls with a memo](09-memo-fib-calls/README.md) | Predict |
| 17 | [Currying a three-argument function](17-curry3/README.md) | Implement |
| 20 | [Chain middleware around a handler](20-middleware-chain/README.md) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/closures-and-functions/01-closure-counter

# one implement exercise (fails until you fill in closures.go)
go test ./topics/closures-and-functions/11-repeat-func

# check the reference solution for an implement exercise
go test -tags solution ./topics/closures-and-functions/11-repeat-func

# all implement exercises against your code
go test ./topics/closures-and-functions/...
```
