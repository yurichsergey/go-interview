# 07 — sync.OnceValue computes a value once

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/patterns/07-oncevalue-lazy) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/patterns/07-oncevalue-lazy/main.go)

## Question

```go
func main() {
	calls := 0
	get := sync.OnceValue(func() int {
		calls++
		return 42
	})
	fmt.Println(get(), get(), calls)
}
```

Predict the output. `sync.OnceValue` returns a function that runs its argument the first time and remembers the result. How many times did the argument run when `calls` is printed?

Run it: `go run ./topics/concurrency/patterns/07-oncevalue-lazy`

<details markdown="1">
<summary>Answer</summary>

```text
42 42 1
```

**Explanation**

- The first call to `get` runs the function, which sets `calls` to `1` and returns `42`.
- The second call returns the remembered `42` without running the function again.
- The arguments of `fmt.Println` are evaluated in order, so `calls` is read after both calls and is `1`.
- `sync.OnceValue` is the Go 1.21 way to make a lazy, one-time value, such as a configuration loaded on first use. It is safe to call from several goroutines.

</details>
