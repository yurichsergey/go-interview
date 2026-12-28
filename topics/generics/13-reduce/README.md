# 13 — Reduce with two type parameters

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/13-reduce) · [generics.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/13-reduce/generics.go) · [generics_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/13-reduce/generics_test.go)

## Task

In `generics.go`, implement `Reduce[T, A any](xs []T, init A, f func(A, T) A) A`. It folds a slice into one value.

- Start with `acc := init`.
- For each element `x` in order, set `acc = f(acc, x)`.
- Return `acc`. For an empty `xs`, that is `init`.

`T` is the element type and `A` is the accumulator type. They can differ. For example, summing `[]int` into a `string` is allowed. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/generics/13-reduce
```

The tests fail until you implement the function.

## Hints

- The whole function is one loop over `xs`.
- Use a separate variable for the accumulator, so `init` is not changed.
- Two type parameters let the accumulator be a different type from the elements.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Reduce` is the generic version of a `for` loop that sums or joins. The loop body is the function `f`, so one function covers many uses.
- Two type parameters are needed when the result type differs from the element type. With only `T`, the result would have to be an element.
- The empty case needs no special code. The loop does not run, so `init` is returned.

```go
func Reduce[T, A any](xs []T, init A, f func(A, T) A) A {
	acc := init
	for _, x := range xs {
		acc = f(acc, x)
	}
	return acc
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/generics/13-reduce`.

</details>
