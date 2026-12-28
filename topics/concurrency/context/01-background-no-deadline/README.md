# 01 — The background context

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/context/01-background-no-deadline) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/context/01-background-no-deadline/main.go)

## Question

```go
func main() {
	ctx := context.Background()
	deadline, ok := ctx.Deadline()

	fmt.Println(ctx.Err())
	fmt.Println(ctx.Done() == nil)
	fmt.Println(deadline.IsZero(), ok)
}
```

Predict every line the program prints. Can `context.Background()` ever be cancelled?

Run it: `go run ./topics/concurrency/context/01-background-no-deadline`

<details markdown="1">
<summary>Answer</summary>

```text
<nil>
true
true false
```

**Explanation**

- `context.Background()` is never cancelled and has no deadline. `Err` returns `nil`.
- `Done` returns `nil` for such a context. A nil channel in a `select` is never ready (see channels exercise 09), so waiting on it blocks forever, which is correct here.
- `Deadline` returns the zero time and `false`. Use `Background` as the root of a context tree, in `main`, tests and top-level requests. Do not store it in a struct as a placeholder for a real context.

</details>
