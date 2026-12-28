# 11 — A table test for Clamp

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/11-table-clamp) · [tests.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/11-table-clamp/tests.go) · [tests_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/11-table-clamp/tests_test.go)

## Task

In `tests.go`, implement `Clamp(x, lo, hi int) int`. It limits `x` to the range from `lo` to `hi`:

- Below `lo`, return `lo`.
- Above `hi`, return `hi`.
- Otherwise return `x`.

The test file is already written as a table test. Read it to see the pattern: a slice of named cases, and one loop that runs them all. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/testing-and-benchmarks/11-table-clamp
```

The tests fail until you implement the function. Run one case by name with `go test -run 'TestClamp' -v`, and read the output.

## Hints

- Two `if` statements are enough: one for below `lo`, one for above `hi`.
- The built-in `min` and `max` (Go 1.21) can do it in one line.
- Check the edges: the test includes `x == lo`, `x == hi`, and a range where `lo == hi`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `max(x, lo)` raises `x` to at least `lo`. Then `min(..., hi)` lowers it to at most `hi`.
- Both edges are inclusive, so `x == lo` and `x == hi` return themselves.
- A table test puts every case in one place. When one fails, the message names the case, so you can see which row broke.

```go
func Clamp(x, lo, hi int) int {
	return min(max(x, lo), hi)
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/testing-and-benchmarks/11-table-clamp`.

</details>
