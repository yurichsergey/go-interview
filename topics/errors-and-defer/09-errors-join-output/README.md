# 09 — Joining several errors

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/09-errors-join-output) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/09-errors-join-output/main.go)

## Question

```go
func main() {
	a := errors.New("disk full")
	b := errors.New("bad input")

	joined := errors.Join(a, nil, b)
	fmt.Println(joined)
	fmt.Println(errors.Is(joined, b))
	fmt.Println(errors.Join(nil, nil) == nil)
}
```

Predict the four lines. How does `errors.Join` print several errors? Does it skip `nil` values? What does it return when every argument is `nil`?

Run it: `go run ./topics/errors-and-defer/09-errors-join-output`

<details markdown="1">
<summary>Answer</summary>

```text
disk full
bad input
true
true
```

**Explanation**

- `errors.Join` returns one error that holds all the non-nil errors. Its message is the messages joined with newlines.
- A `nil` argument is skipped, so it does not add an empty line.
- `errors.Is` on the joined error checks each of the joined errors, so it finds `b`.
- When every argument is `nil`, `Join` returns `nil`. That makes it safe to call with the errors of a loop that may have none.

</details>
