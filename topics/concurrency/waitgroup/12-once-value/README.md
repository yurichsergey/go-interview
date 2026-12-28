# 12 — sync.OnceValue caches a result

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/waitgroup/12-once-value) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/waitgroup/12-once-value/main.go)

## Question

```go
func main() {
	calls := 0
	load := sync.OnceValue(func() int {
		calls++
		fmt.Println("computing")
		return 42
	})

	fmt.Println(load())
	fmt.Println(load())
	fmt.Println("calls:", calls)
}
```

Predict every line the program prints. How many times is the function called?

Run it: `go run ./topics/concurrency/waitgroup/12-once-value`

<details markdown="1">
<summary>Answer</summary>

```text
computing
42
42
calls: 1
```

**Explanation**

- `sync.OnceValue` (Go 1.21 and later) wraps a function that returns a value. The first call runs the function and stores the result. Later calls return the stored result.
- The second `load()` prints `42` without printing `"computing"` again, so `calls` stays at `1`.
- Use it for values that are expensive to compute and do not change, such as a parsed config. `sync.OnceFunc` is the version without a return value (exercise 13).

</details>
