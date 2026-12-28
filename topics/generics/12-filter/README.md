# 12 — A generic Filter

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/12-filter) · [generics.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/12-filter/generics.go) · [generics_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/12-filter/generics_test.go)

## Task

In `generics.go`, implement `Filter[T any](xs []T, keep func(T) bool) []T`. It returns the elements of `xs` for which `keep` returns `true`, in their original order.

- Build a new slice. Do not change `xs`.
- When nothing matches, return an empty slice.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/generics/12-filter
```

The tests fail until you implement the function.

## Hints

- `make([]T, 0, len(xs))` gives an empty slice with room for all the elements.
- Loop over `xs`, and `append` each element for which `keep(x)` is `true`.
- Because `T` is any type, you cannot compare elements. The function `keep` decides which ones to keep.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `keep` is the only thing that knows about the elements. Filter does not need any constraint on `T`, so it works for any type.
- A new slice is allocated, so the caller's input keeps its values.
- Starting with `make` and a capacity avoids repeated growth. The capacity is an upper bound, so the result is never larger than the input.

```go
func Filter[T any](xs []T, keep func(T) bool) []T {
	out := make([]T, 0, len(xs))
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/generics/12-filter`.

</details>
