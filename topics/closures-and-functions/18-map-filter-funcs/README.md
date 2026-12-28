# 18 — Map and Filter with function parameters

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/18-map-filter-funcs) · [closures.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/18-map-filter-funcs/closures.go) · [closures_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/18-map-filter-funcs/closures_test.go)

## Task

In `closures.go`, implement two functions that take a function as a parameter:

- `Map(xs []int, f func(int) int) []int` — return a new slice with `f` applied to each element, in order.
- `Filter(xs []int, p func(int) bool) []int` — return a new slice with the elements for which `p` returns `true`, in order.

Neither function may change `xs`. Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/closures-and-functions/18-map-filter-funcs
```

The tests fail until you implement the functions.

## Hints

- Each function is one loop, with a new slice for the result.
- `Map` appends `f(x)`. `Filter` appends `x` only when `p(x)` is `true`.
- Build a new slice. Writing into `xs` would change the caller's data.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Passing the behaviour as a function keeps `Map` and `Filter` general. They know nothing about squares or thresholds.
- Both build a new slice, so the input is not changed. The test checks this.
- These two functions are the building blocks of functional-style code. Go's standard library does not have them for slices yet, so people write them or use a generic version.

```go
func Map(xs []int, f func(int) int) []int {
	out := make([]int, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func Filter(xs []int, p func(int) bool) []int {
	var out []int
	for _, x := range xs {
		if p(x) {
			out = append(out, x)
		}
	}
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/closures-and-functions/18-map-filter-funcs`.

</details>
