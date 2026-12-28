# 09 — Generic functions as values

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/09-generic-func-value) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/09-generic-func-value/main.go)

## Question

```go
func Identity[T any](v T) T {
	return v
}

func Apply[T any](f func(T) T, v T) T {
	return f(v)
}

func main() {
	f := Identity[string]
	fmt.Println(f("hi"))

	fmt.Println(Apply(Identity[int], 42))
	fmt.Printf("%T\n", f)
}
```

Predict the three lines. A generic function on its own is not a value. What does `Identity[string]` give you, and what is its type?

Run it: `go run ./topics/generics/09-generic-func-value`

<details markdown="1">
<summary>Answer</summary>

```text
hi
42
func(string) string
```

**Explanation**

- `Identity` cannot be assigned to a variable without a type argument, because the compiler does not know which version to use. `Identity[string]` picks one version.
- The result is an ordinary function value with type `func(string) string`, so `f("hi")` works as usual.
- `Apply(Identity[int], 42)` passes an instantiated function. `Apply` then infers its own `T` from the function and the value.
- Writing `Identity` alone as a value (without brackets) is allowed only when the type can be inferred from where it is used, as in some function-argument positions.

</details>
