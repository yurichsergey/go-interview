# 10 — Compare a wrapped error with errors.Is

**Difficulty:** Medium · **Type:** Predict the output

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/errors-and-defer/10-sentinel-vs-wrapped-compare) · [main.go](https://github.com/yurichsergey/go-interview/blob/main/topics/errors-and-defer/10-sentinel-vs-wrapped-compare/main.go)

## Question

```go
var ErrClosed = errors.New("closed")

func read(wrap bool) error {
	if wrap {
		return fmt.Errorf("read: %w", ErrClosed)
	}
	return ErrClosed
}

func main() {
	fmt.Println(read(false) == ErrClosed)

	err := read(true)
	fmt.Println(err == ErrClosed)
	fmt.Println(errors.Is(err, ErrClosed))
	fmt.Println(err)
}
```

Predict the four lines. Which comparisons are true when the error is wrapped, and which function finds it anyway?

Run it: `go run ./topics/errors-and-defer/10-sentinel-vs-wrapped-compare`

<details markdown="1">
<summary>Answer</summary>

```text
true
false
true
read: closed
```

**Explanation**

- `==` compares the error value itself. An unwrapped sentinel error is equal to itself, so the first line is `true`.
- The wrapped error is a different value, even though it contains `ErrClosed`. So `err == ErrClosed` is `false`.
- `errors.Is` follows the wrap chain, so it finds `ErrClosed` inside.
- Always use `errors.Is` for sentinel errors, because callers may get them wrapped.

</details>
