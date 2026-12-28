# 08 — Wrapping an error with %w

**Difficulty:** Easy · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/08-wrap-with-percent-w) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/08-wrap-with-percent-w/main.go)

## Question

```go
var ErrNotFound = errors.New("not found")

func find(id int) error {
	return fmt.Errorf("find user %d: %w", id, ErrNotFound)
}

func main() {
	err := find(7)
	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrNotFound))
	fmt.Println(errors.Unwrap(err) == ErrNotFound)
	fmt.Println(errors.Unwrap(errors.Unwrap(err)))
}
```

Predict the four lines. What is the text of `err`? What does `errors.Unwrap` return once, and what does it return twice?

Run it: `go run ./topics/errors-and-defer/08-wrap-with-percent-w`

<details markdown="1">
<summary>Answer</summary>

```text
find user 7: not found
true
true
<nil>
```

**Explanation**

- `%w` builds a new error whose message is the formatted text, and which keeps the wrapped error inside it.
- `errors.Is` walks the chain of wrapped errors, so it finds `ErrNotFound` one level down.
- `errors.Unwrap` takes one step. The first call returns `ErrNotFound`. A second call on `ErrNotFound` returns `nil`, because `errors.New` does not wrap anything.
- `%v` would also format the message, but it would not keep the chain, so `errors.Is` would be false. Use `%w` when callers need to check the cause.

</details>
