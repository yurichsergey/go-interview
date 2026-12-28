# 22 — Generic Map, Filter and Reduce

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/slices/22-generic-map-filter-reduce) · [slices.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/22-generic-map-filter-reduce/slices.go) · [slices_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/slices/22-generic-map-filter-reduce/slices_test.go)

## Task

In `slices.go`, implement three generic helpers.

```go
func Map[T, U any](s []T, f func(T) U) []U
func Filter[T any](s []T, pred func(T) bool) []T
func Reduce[T, A any](s []T, init A, f func(acc A, v T) A) A
```

- `Map` applies `f` to each element and returns a new slice. The output type `U` can differ from `T`.
- `Filter` returns a new slice with the elements for which `pred` is `true`, in order. It must not modify `s`.
- `Reduce` starts with `init` and folds the elements from left to right.

## Run the tests

```bash
go test ./topics/slices/22-generic-map-filter-reduce
```

## Hints

- Each function is a single loop over `s`.
- In `Map`, you know the output length in advance, so `make` with a capacity saves reallocations.
- Start `Reduce` with `acc := init`. What should an empty slice return?

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- These are the three building blocks of functional-style slice processing. Go has no built-in `map`/`filter` for slices, so they are written by hand (or come from third-party libraries). Since Go 1.23 the standard library has iterator-based versions in `slices` and `maps`.
- `Map` preallocates `make([]U, 0, len(s))`, so `append` never reallocates.
- `Filter` returns a new slice, so the input stays untouched. Compare this with exercise 16, where in-place filtering changes the input on purpose.
- `Reduce` returns `init` for an empty slice, which is why it takes an explicit starting value.
- Two type parameters (`[T, U any]`) let the output type differ from the input type.

```go
func Map[T, U any](s []T, f func(T) U) []U {
	out := make([]U, 0, len(s))
	for _, v := range s {
		out = append(out, f(v))
	}
	return out
}

func Filter[T any](s []T, pred func(T) bool) []T {
	var out []T
	for _, v := range s {
		if pred(v) {
			out = append(out, v)
		}
	}
	return out
}

func Reduce[T, A any](s []T, init A, f func(acc A, v T) A) A {
	acc := init
	for _, v := range s {
		acc = f(acc, v)
	}
	return acc
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/slices/22-generic-map-filter-reduce`.

</details>
