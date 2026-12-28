# Go Errors and Defer — Exercises

20 exercises on errors, `defer`, `panic` and `recover` in Go, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run` to check. The answer is in the README.
- **Implement** — fill in the stub in `errors.go`, then run `go test` until it passes. A reference solution is in `solution.go`.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [Deferred calls run last in, first out](01-defer-lifo/README.md) | Predict |
| 02 | [Deferred arguments are evaluated at the defer](02-defer-args-evaluated/README.md) | Predict |
| 03 | [A deferred closure reads the variable when it runs](03-defer-closure-sees-final/README.md) | Predict |
| 05 | [Defers in a loop run when the function returns](05-defer-in-loop/README.md) | Predict |
| 08 | [Wrapping an error with %w](08-wrap-with-percent-w/README.md) | Predict |
| 11 | [A sentinel error for division by zero](11-divide-sentinel/README.md) | Implement |
| 12 | [Wrap errors with context](12-wrap-port-parse/README.md) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 04 | [A deferred function can change a named result](04-defer-modifies-named-result/README.md) | Predict |
| 07 | [A panic runs the defers of every frame it passes](07-panic-runs-defers/README.md) | Predict |
| 09 | [Joining several errors](09-errors-join-output/README.md) | Predict |
| 10 | [Compare a wrapped error with errors.Is](10-sentinel-vs-wrapped-compare/README.md) | Predict |
| 13 | [Find a typed error with errors.As](13-validate-as/README.md) | Implement |
| 14 | [Close everything and join the errors](14-close-all-join/README.md) | Implement |
| 15 | [Turn a panic into an error](15-safe-call/README.md) | Implement |
| 16 | [A defer that logs entry and exit](16-enter-exit-log/README.md) | Implement |
| 17 | [A Must helper that panics on error](17-must-helper/README.md) | Implement |
| 18 | [Find the root cause of a wrapped error](18-root-cause/README.md) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 06 | [recover works only when called by the deferred function](06-recover-only-in-deferred-call/README.md) | Predict |
| 19 | [Keep going and report every error](19-parse-all/README.md) | Implement |
| 20 | [Match errors with a custom Is method](20-custom-is/README.md) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/errors-and-defer/01-defer-lifo

# one implement exercise (fails until you fill in errors.go)
go test ./topics/errors-and-defer/11-divide-sentinel

# check the reference solution for an implement exercise
go test -tags solution ./topics/errors-and-defer/11-divide-sentinel

# all implement exercises against your code
go test ./topics/errors-and-defer/...
```
