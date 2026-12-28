# 01 — A pointer to a local variable

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/pointers-and-memory/01-pointer-to-local) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/pointers-and-memory/01-pointer-to-local/main.go)

## Question

```go
func newCounter(start int) *int {
	n := start
	return &n
}

func main() {
	p := newCounter(5)
	*p++

	q := newCounter(5)
	fmt.Println(*p, *q, p == q)
}
```

Predict the output. `n` is a local variable, and it is gone when `newCounter` returns. Is it safe to return its address? Do `p` and `q` point to the same integer?

Run it: `go run ./topics/pointers-and-memory/01-pointer-to-local`

<details markdown="1">
<summary>Answer</summary>

```text
6 5 false
```

**Explanation**

- Returning `&n` is safe in Go. The compiler notices that `n` outlives the function, and it allocates `n` on the heap. This is called escape analysis.
- Each call to `newCounter` creates a new variable, so `p` and `q` point to different integers.
- `*p++` changes the value behind `p` only, so `*p` is `6` and `*q` is still `5`.
- Whether a variable lives on the stack or the heap is an implementation detail. You do not need to manage it by hand.

</details>
