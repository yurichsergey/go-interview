# 05 — Passing a slice with ... shares its array

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/05-variadic-shares-slice) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/05-variadic-shares-slice/main.go)

## Question

```go
func set(xs ...int) {
	xs[0] = 9
}

func main() {
	a := []int{1, 2}
	set(a...)
	fmt.Println(a)

	set(3, 4)
	fmt.Println(a)
}
```

Predict the two lines. `set(a...)` passes the slice itself, not a copy of it. What does `set(3, 4)` do to `a`?

Run it: `go run ./topics/closures-and-functions/05-variadic-shares-slice`

<details markdown="1">
<summary>Answer</summary>

```text
[9 2]
[9 2]
```

**Explanation**

- Writing `a...` passes the slice `a` to the variadic parameter, with no copy. Inside `set`, `xs` and `a` share one array, so `xs[0] = 9` changes `a`.
- `set(3, 4)` builds a new slice from the two arguments. It changes only that new slice, so `a` is unchanged from the previous line.
- The second line still shows `[9 2]`, so the value `9` from the first call is kept.
- If a function must not change its variadic input, copy the slice first.

</details>
