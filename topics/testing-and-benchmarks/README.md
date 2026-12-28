# Go Testing and Benchmarks — Exercises

20 exercises on testing, `httptest`, benchmarks and fuzzing in Go, from easy to hard. Each exercise is its own folder with a `README.md` that holds the question and a collapsible answer.

There are two kinds of exercise:

- **Predict the output** — read the code, predict what it prints, then run it with `go run` to check. The answer is in the README. These programs print only values that stay the same between runs, such as status codes and counts, never timings.
- **Implement** — fill in the stub in `tests.go`, then run `go test` until it passes. The test file is already written, and it is part of the lesson. A reference solution is in `solution.go`.

The predict exercises import `testing` and `net/http/httptest` from a plain `main` program. The implement exercises use `_test.go` files, which is how Go tests normally work.

## Exercises

### Easy

| # | Exercise | Type |
|---|----------|------|
| 01 | [Test a handler with httptest.NewRecorder](01-httptest-recorder/README.md) | Predict |
| 02 | [The status and type a handler gets by default](02-httptest-default-status/README.md) | Predict |
| 03 | [The body of http.NotFound](03-httptest-not-found/README.md) | Predict |
| 04 | [Setting a request header in a test](04-httptest-request-header/README.md) | Predict |
| 10 | [Test the method branch of a handler](10-method-not-allowed/README.md) | Predict |
| 11 | [A table test for Clamp](11-table-clamp/README.md) | Implement |
| 12 | [Subtests and named cases](12-subtests-parse-yesno/README.md) | Implement |
| 13 | [A test helper with t.Helper](13-helper-reverse/README.md) | Implement |

### Medium

| # | Exercise | Type |
|---|----------|------|
| 05 | [A real HTTP server for a test](05-httptest-server/README.md) | Predict |
| 06 | [Count allocations with testing.AllocsPerRun](06-allocs-zero/README.md) | Predict |
| 07 | [A slice stored in a global allocates](07-allocs-one/README.md) | Predict |
| 08 | [Read a benchmark result from code](08-benchmark-bytes/README.md) | Predict |
| 14 | [Write a benchmark next to the test](14-benchmark-join/README.md) | Implement |
| 16 | [Compare floats with a tolerance in a table test](16-float-stats/README.md) | Implement |
| 17 | [Test an HTTP handler with a table of methods](17-health-handler/README.md) | Implement |
| 18 | [Benchmarks with sub-benchmarks](18-sum-benchmarks/README.md) | Implement |
| 19 | [Parallel subtests](19-parallel-squares/README.md) | Implement |
| 20 | [Write a table test for a parser](20-slugify/README.md) | Implement |

### Hard

| # | Exercise | Type |
|---|----------|------|
| 09 | [Allocations per operation in a benchmark](09-benchmark-allocs-per-op/README.md) | Predict |
| 15 | [Fuzz a round trip](15-fuzz-rle/README.md) | Implement |

## Running

From the repository root:

```bash
# predict-output exercises
go run ./topics/testing-and-benchmarks/01-httptest-recorder

# one implement exercise (fails until you fill in tests.go)
go test ./topics/testing-and-benchmarks/11-table-clamp

# check the reference solution for an implement exercise
go test -tags solution ./topics/testing-and-benchmarks/11-table-clamp

# run the benchmarks of an exercise
go test -bench . -benchmem -tags solution ./topics/testing-and-benchmarks/14-benchmark-join

# all implement exercises against your code
go test ./topics/testing-and-benchmarks/...
```
