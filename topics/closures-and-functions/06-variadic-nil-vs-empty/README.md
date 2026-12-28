# 06 — A variadic parameter with no arguments is nil

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/06-variadic-nil-vs-empty) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/06-variadic-nil-vs-empty/main.go)

## Question

```go
func count(xs ...string) (int, bool) {
	return len(xs), xs == nil
}

func main() {
	fmt.Println(count())
	fmt.Println(count([]string{}...))
	fmt.Println(count("a"))
}
```

Predict the three lines. Each call prints the length and whether `xs` is `nil`. Which calls give a `nil` slice, and which give an empty one that is not `nil`?

Run it: `go run ./topics/closures-and-functions/06-variadic-nil-vs-empty`

<details markdown="1">
<summary>Answer</summary>

```text
0 true
0 false
1 false
```

**Explanation**

- Calling `count()` with no arguments gives a `nil` slice. The variadic parameter is `nil` when nothing is passed.
- `count([]string{}...)` passes an empty slice that is not `nil`, so `xs == nil` is `false`, although the length is still `0`.
- `count("a")` builds a new one-element slice, so the length is `1` and the slice is not `nil`.
- `len` works on both a `nil` slice and an empty one, so most code does not need the difference. Use `== nil` only when it matters, such as in an API that treats "no value" differently from "empty".

</details>
