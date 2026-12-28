# 18 — Benchmarks with sub-benchmarks

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/18-sum-benchmarks) · [tests.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/18-sum-benchmarks/tests.go) · [tests_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/18-sum-benchmarks/tests_test.go)

## Task

In `tests.go`, implement `Sum(xs []int) int`. It returns the total of the values, and `0` for an empty slice.

The test file has a test and a benchmark. The benchmark runs `Sum` on two input sizes with `b.Run`, so the output has one line per size. Run it after your test passes:

```bash
go test -bench Sum -benchmem ./topics/testing-and-benchmarks/18-sum-benchmarks
```

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/testing-and-benchmarks/18-sum-benchmarks
```

The tests fail until you implement the function.

## Hints

- A loop that adds each element to a total is enough.
- A benchmark's `b.N` loop must call the code under test every time, or the result is meaningless.
- Compare the `n=10` and `n=1000` lines. A linear function takes about 100 times longer on the bigger input.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Sum` is one pass over the slice, so its cost grows linearly with the length.
- A nil or empty slice has no elements, so the loop runs zero times and the total is `0`, with no special case.
- Sub-benchmarks keep the setup separate. The inputs are built once per size, and only the `Sum` call is timed inside each `b.Run`.

```go
func Sum(xs []int) int {
	total := 0
	for _, x := range xs {
		total += x
	}
	return total
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/testing-and-benchmarks/18-sum-benchmarks`.

</details>
