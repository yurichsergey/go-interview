# 10 — any satisfies comparable, but comparing can panic

**Difficulty:** Hard · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/generics/10-any-compare-panic) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/generics/10-any-compare-panic/main.go)

## Question

```go
func Contains[T comparable](xs []T, v T) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func main() {
	fmt.Println(Contains([]any{1, "a", 2.5}, any("a")))

	defer func() {
		fmt.Println("recovered:", recover())
	}()
	fmt.Println(Contains([]any{[]int{1}}, any([]int{1})))
	fmt.Println("not reached")
}
```

Predict the output. `any` satisfies `comparable` since Go 1.20, so `T` can be `any`. What happens when `x == v` compares two `[]int` values inside interfaces?

Run it: `go run ./topics/generics/10-any-compare-panic`

<details markdown="1">
<summary>Answer</summary>

```text
true
recovered: runtime error: comparing uncomparable type []int
```

**Explanation**

- The first call finds `"a"` and prints `true`. Comparing an `int` with a `string` inside interfaces is just `false`, with no panic.
- The second call compares two interface values that hold `[]int`. A slice is not comparable, so `==` panics at run time, even though the code compiled.
- The `defer` was registered before the panic, so the deferred function recovers it and prints the message. `not reached` is never printed.
- The `comparable` constraint only says the type is allowed in `==`. It does not prevent a run-time panic for an interface that holds a slice, a map or a function.

</details>
