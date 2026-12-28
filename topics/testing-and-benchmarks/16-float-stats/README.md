# 16 — Compare floats with a tolerance in a table test

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/testing-and-benchmarks/16-float-stats) · [tests.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/16-float-stats/tests.go) · [tests_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/testing-and-benchmarks/16-float-stats/tests_test.go)

## Task

In `tests.go`, implement `Stats(xs []float64) (min, max, mean float64)`. It returns the smallest value, the largest value and the average. For an empty slice, all three are `0`.

The test compares results with `near`, which allows a tiny difference. Floats are approximate, so `0.1 + 0.2 == 0.3` is `false`. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/testing-and-benchmarks/16-float-stats
```

The tests fail until you implement the function.

## Hints

- Start `min` and `max` at the first element, so the loop can compare from the second one.
- Add the values into a `sum`, then divide by `float64(len(xs))`. Convert the length first, because dividing a float by an int does not compile.
- Handle the empty slice before you read `xs[0]`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The first element seeds both `min` and `max`, so the loop does not need a special first step.
- The mean is `sum / float64(len(xs))`. Go does not mix `float64` and `int` in arithmetic, so the length has to be converted.
- The empty check comes first, so `xs[0]` is never read from an empty slice.
- The test uses `near` rather than `==`, because the mean of a few floats is rarely exact. This is a standard habit for float tests.

```go
func Stats(xs []float64) (min, max, mean float64) {
	if len(xs) == 0 {
		return 0, 0, 0
	}
	min, max = xs[0], xs[0]
	sum := 0.0
	for _, x := range xs {
		if x < min {
			min = x
		}
		if x > max {
			max = x
		}
		sum += x
	}
	return min, max, sum / float64(len(xs))
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/testing-and-benchmarks/16-float-stats`.

</details>
