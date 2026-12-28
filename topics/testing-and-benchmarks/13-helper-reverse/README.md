# 13 — A test helper with t.Helper

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/13-helper-reverse) · [tests.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/13-helper-reverse/tests.go) · [tests_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/13-helper-reverse/tests_test.go)

## Task

In `tests.go`, implement `Reverse(xs []int) []int`. It returns a new slice with the elements in reverse order.

- Do not change `xs`.
- A `nil` or empty input gives an empty slice.

The test file has an `assertInts` helper that calls `t.Helper()`. When it fails, the message points at the line in the test that called it, not at the helper. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/testing-and-benchmarks/13-helper-reverse
```

The tests fail until you implement the function.

## Hints

- `make([]int, len(xs))` allocates the result. Fill it from the end, using `out[len(xs)-1-i] = x`.
- Writing into a new slice keeps the input unchanged.
- The helper is not part of the exercise, but read it: a helper that calls `t.Helper()` makes failures easier to read.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The output index is mirrored, so the first input element goes to the last position of the result.
- The result is a new slice, so the input is not changed, and the test checks this.
- `t.Helper` is the reason a failure from `assertInts` points at the calling line. Without it, every failure would point at the same line inside the helper, and it would be hard to tell which case broke.

```go
func Reverse(xs []int) []int {
	out := make([]int, len(xs))
	for i, x := range xs {
		out[len(xs)-1-i] = x
	}
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/testing-and-benchmarks/13-helper-reverse`.

</details>
