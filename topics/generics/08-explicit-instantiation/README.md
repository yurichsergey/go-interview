# 08 — When to write the type argument

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/08-explicit-instantiation) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/08-explicit-instantiation/main.go)

## Question

```go
func Max[T int | float64](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func main() {
	fmt.Println(Max(3, 7))
	fmt.Println(Max[float64](3, 2.5))
	fmt.Printf("%T\n", Max[float64](1, 2))
}
```

Predict the three lines. In the second call, why is `3` a `float64` and not an `int`? What does `%T` print for the third call?

Run it: `go run ./topics/generics/08-explicit-instantiation`

<details markdown="1">
<summary>Answer</summary>

```text
7
3
float64
```

**Explanation**

- `Max(3, 7)` has untyped integer constants and no other clue, so `T` is inferred as `int`.
- `Max[float64](3, 2.5)` names the type argument. The constant `3` then becomes a `float64`, and the result is `3`, which prints without a decimal point.
- Writing the type argument is needed when the arguments cannot decide it, for example when they are untyped constants of different kinds or when the function has no parameters that use `T`.
- Go does not infer `T` from the return type alone, so `var x float64 = Zero()` would not compile without `Zero[float64]()`.

</details>
