# 15 — Type assertions: comma-ok and panic

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/15-type-assertion) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/15-type-assertion/main.go)

## Question

```go
func main() {
	var x any = "hello"

	s, ok := x.(string)
	fmt.Println(s, ok)

	n, ok := x.(int)
	fmt.Println(n, ok)

	defer func() {
		fmt.Println("recovered:", recover())
	}()
	_ = x.(int)
	fmt.Println("not reached")
}
```

Predict every line the program prints. Which form of the assertion panics?

Run it: `go run ./topics/interfaces/15-type-assertion`

<details markdown="1">
<summary>Answer</summary>

```text
hello true
0 false
recovered: interface conversion: interface {} is string, not int
```

**Explanation**

- `x.(T)` with two results (`v, ok := x.(T)`) never panics. When the assertion fails, it returns the zero value and `false`.
- `x.(T)` with one result panics when `x` does not hold a `T`.
- Use the comma-ok form whenever the type might not match, which is most of the time with `any`.

</details>
