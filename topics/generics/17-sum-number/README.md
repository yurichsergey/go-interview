# 17 — Sum any number type

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/17-sum-number) · [generics.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/17-sum-number/generics.go) · [generics_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/17-sum-number/generics_test.go)

## Task

In `generics.go`, implement `Sum[T Number](xs []T) T`. It returns the total of the values in `xs`. The `Number` constraint is already declared and covers `int`, `int64` and `float64`, including named types whose underlying type is one of them. For an empty slice, return `0`.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/generics/17-sum-number
```

The tests fail until you implement the function.

## Hints

- Start with `var total T`. Its zero value is `0` for every type in the constraint.
- Add each element to `total` in a loop.
- The `Celsius` test shows that a named type with the same underlying type works too.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `var total T` starts at the zero value for whichever type is used, so the function needs no special case for the empty slice.
- `+=` is allowed because every type in the union supports `+`. The `~` in `Number` lets `Celsius` through.
- This is the same idea as exercise 04 in this chapter, moved to a named function that takes a slice.

```go
func Sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/generics/17-sum-number`.

</details>
