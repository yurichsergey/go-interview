# 04 — A deferred function can change a named result

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/04-defer-modifies-named-result) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/04-defer-modifies-named-result/main.go)

## Question

```go
func double() (n int) {
	defer func() { n *= 2 }()
	n = 5
	return n + 1
}

func plain() int {
	x := 5
	defer func() { x *= 2 }()
	return x + 1
}

func main() {
	fmt.Println("named", double())
	fmt.Println("unnamed", plain())
}
```

Predict the two lines. What does `return n + 1` store, and does the deferred function see it? Which function can change the value that the caller gets?

Run it: `go run ./topics/errors-and-defer/04-defer-modifies-named-result`

<details markdown="1">
<summary>Answer</summary>

```text
named 12
unnamed 6
```

**Explanation**

- In `double`, `return n + 1` first stores `6` in the named result `n`. Then the deferred closure runs and doubles `n` to `12`. The caller gets the final value of `n`.
- In `plain`, `return x + 1` computes `6` and copies it into an unnamed result slot. The deferred closure changes `x`, which is only a local variable now, so the caller still gets `6`.
- This is why a deferred function can change the error it returns, which is a common pattern for cleanup code. It works only with named results.

</details>
