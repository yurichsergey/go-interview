# 05 — A type switch on a type parameter

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/05-type-switch-on-param) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/05-type-switch-on-param/main.go)

## Question

```go
func Describe[T any](v T) string {
	switch any(v).(type) {
	case int:
		return "int"
	case string:
		return "string"
	default:
		return "other"
	}
}

func main() {
	fmt.Println(Describe(3), Describe("x"), Describe(2.5))

	var e error
	fmt.Println(Describe(e))
}
```

Predict the two lines. Inside a generic function, `v` has type `T`, not a concrete type. How does `any(v)` let the type switch see the real type? What happens when `T` is an interface type holding no value?

Run it: `go run ./topics/generics/05-type-switch-on-param`

<details markdown="1">
<summary>Answer</summary>

```text
int string other
other
```

**Explanation**

- A type switch needs an interface value. Converting `v` with `any(v)` gives one, and the switch then sees the dynamic type, which is `int` for `3`.
- `2.5` is a `float64`, which matches neither case, so it prints `other`.
- `var e error` is a nil interface. `T` is `error`, and `any(v)` is a nil `any`. Its switch falls to `default`, so the output is `other`.
- A type switch on `T` is a sign that a generic function may need an ordinary interface or a separate function per type. Use it sparingly.

</details>
