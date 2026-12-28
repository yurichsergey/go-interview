# 04 — Calling a nil function value

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/04-nil-func-call) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/04-nil-func-call/main.go)

## Question

```go
func main() {
	var f func(int) int
	fmt.Println(f == nil)

	defer func() {
		fmt.Println("recovered:", recover())
	}()
	fmt.Println(f(1))
	fmt.Println("not reached")
}
```

Predict the two lines. A function variable can be `nil`, just like a pointer. What happens when you call one?

Run it: `go run ./topics/closures-and-functions/04-nil-func-call`

<details markdown="1">
<summary>Answer</summary>

```text
true
recovered: runtime error: invalid memory address or nil pointer dereference
```

**Explanation**

- The zero value of a function type is `nil`, so `f == nil` is `true`. Comparing a function with `nil` is the only comparison Go allows on functions.
- Calling a `nil` function panics. The runtime reports it as a nil pointer dereference.
- The panic stops the call to `f(1)`, so `not reached` is never printed. The deferred function recovers it and prints the message.
- Check for `nil` before calling an optional callback, such as a hook that a caller may leave out.

</details>
