# 02 — The zero value of a type parameter

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/02-zero-value-generic) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/02-zero-value-generic/main.go)

## Question

```go
func Zero[T any]() T {
	var zero T
	return zero
}

func main() {
	fmt.Printf("%q\n", Zero[string]())
	fmt.Println(Zero[int](), Zero[bool]())
	fmt.Println(Zero[*int]() == nil)
	fmt.Println(Zero[[]int]() == nil)
}
```

Predict the four lines. `Zero` has no argument to infer `T` from, so the type is written in brackets. What is the zero value of each type?

Run it: `go run ./topics/generics/02-zero-value-generic`

<details markdown="1">
<summary>Answer</summary>

```text
""
0 false
true
true
```

**Explanation**

- `var zero T` declares a variable of the type argument, and it holds that type's zero value.
- The zero value of a `string` is `""`, of an `int` is `0`, of a `bool` is `false`, of a pointer and of a slice is `nil`.
- `Zero` has no parameters, so the compiler cannot infer `T`. You must write `Zero[string]()`.
- Generic code can use `var zero T` to return "nothing" for any type, which is a common pattern for functions that return `(T, bool)`.

</details>
