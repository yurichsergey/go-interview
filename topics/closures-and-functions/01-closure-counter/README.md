# 01 — Each closure keeps its own variable

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/01-closure-counter) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/01-closure-counter/main.go)

## Question

```go
func counter() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

func main() {
	a := counter()
	b := counter()
	fmt.Println(a(), a(), b())
	fmt.Println(a())
}
```

Predict the two lines. Does `b` share the variable `n` with `a`? Does `n` still exist after `counter` returns?

Run it: `go run ./topics/closures-and-functions/01-closure-counter`

<details markdown="1">
<summary>Answer</summary>

```text
1 2 1
3
```

**Explanation**

- A closure captures variables, not their values. The returned function keeps `n` alive after `counter` returns.
- Each call to `counter` creates a new `n`. So `a` and `b` each have their own counter.
- `a()` is called twice before `b()`, so `a` returns `1` and `2`, and `b` returns `1`.
- A later call to `a()` continues from `2`, giving `3`.

</details>
