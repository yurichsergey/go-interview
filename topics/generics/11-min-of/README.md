# 11 — The smallest value of any ordered type

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/11-min-of) · [generics.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/11-min-of/generics.go) · [generics_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/11-min-of/generics_test.go)

## Task

In `generics.go`, implement `MinOf[T cmp.Ordered](xs []T) (T, bool)`. It returns the smallest value in `xs`.

- The second result is `true` when there is a value to return.
- For an empty slice, return the zero value of `T` and `false`.

`cmp.Ordered` is the standard constraint for types that support `<`. It covers integers, floats and strings. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/generics/11-min-of
```

The tests fail until you implement the function.

## Hints

- Handle the empty slice first, so `xs[0]` is never read from an empty slice.
- Start with the first element as the smallest, then compare the rest with `<`.
- `var zero T` gives the zero value for any `T`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `cmp.Ordered` allows `<`, so the same loop works for ints, floats and strings.
- The empty check comes first, so the function never reads `xs[0]` from an empty slice.
- Returning `(zero, false)` is the usual Go shape for "no result", and it works for every `T` without knowing what `T` is.

```go
func MinOf[T cmp.Ordered](xs []T) (T, bool) {
	var zero T
	if len(xs) == 0 {
		return zero, false
	}
	m := xs[0]
	for _, x := range xs[1:] {
		if x < m {
			m = x
		}
	}
	return m, true
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/generics/11-min-of`.

</details>
