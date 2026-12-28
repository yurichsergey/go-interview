# 01 — Type parameters are inferred from the arguments

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/01-type-param-inference) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/01-type-param-inference/main.go)

## Question

```go
func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func main() {
	lens := Map([]string{"go", "rust", "c"}, func(s string) int { return len(s) })
	fmt.Println(lens)
	fmt.Printf("%T\n", lens)
	fmt.Println(Map([]int{1, 2}, func(n int) string { return fmt.Sprint(n * n) }))
}
```

Predict the three lines. Nobody writes `Map[string, int]` here. How does the compiler know `T` and `U`? What is the type of `lens`?

Run it: `go run ./topics/generics/01-type-param-inference`

<details markdown="1">
<summary>Answer</summary>

```text
[2 4 1]
[]int
[1 4]
```

**Explanation**

- The compiler infers `T` from the slice and `U` from the function's return type. You rarely need to write the type arguments.
- `lens` is `[]int`, because `U` is `int`. The `%T` verb shows the inferred type.
- The last call makes `U` a `string`, so the result is a `[]string` and prints as `[1 4]`.
- Inference uses the arguments you pass. When there is nothing to infer from, you must write the type, as exercise 08 shows.

</details>
