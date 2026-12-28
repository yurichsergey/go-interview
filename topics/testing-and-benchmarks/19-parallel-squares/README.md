# 19 — Parallel subtests

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/19-parallel-squares) · [tests.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/19-parallel-squares/tests.go) · [tests_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/19-parallel-squares/tests_test.go)

## Task

In `tests.go`, implement `Squares(n int) []int`. It returns the squares of `0` to `n-1`, in order. `Squares(4)` is `[0 1 4 9]`. For `n` of `0` or less, return an empty slice.

The test calls `t.Parallel()` inside each subtest, so the cases can run at the same time. The function must not share state between calls, because the subtests may overlap. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/testing-and-benchmarks/19-parallel-squares
```

The tests fail until you implement the function. Use `go test -race` too, to check for data races between the parallel subtests.

## Hints

- `for i := range n` loops from `0` to `n-1`, and for `n <= 0` it runs zero times.
- Build the result with `append`, starting from an empty slice, so the empty case returns `[]int{}`.
- Do not keep the result in a package-level variable. Parallel calls would write to the same place.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each call allocates its own slice, so two parallel calls never write to the same memory.
- `range n` gives `0` to `n-1` and does nothing for `n <= 0`, so the empty case needs no check in the loop.
- The capacity uses `max(n, 0)`, so `make` never gets a negative size.
- A `t.Parallel()` subtest waits until the serial subtests finish, and then runs alongside the other parallel ones. A test that relies on order, or on shared state, breaks under this rule.

```go
func Squares(n int) []int {
	out := make([]int, 0, max(n, 0))
	for i := range n {
		out = append(out, i*i)
	}
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/testing-and-benchmarks/19-parallel-squares`.

</details>
