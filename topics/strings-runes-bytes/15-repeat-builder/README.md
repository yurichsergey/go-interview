# 15 — Repeat a string with a builder

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/strings-runes-bytes/15-repeat-builder) · [strings.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/15-repeat-builder/strings.go) · [strings_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/strings-runes-bytes/15-repeat-builder/strings_test.go)

## Task

In `strings.go`, implement `Repeat(s string, n int) string`. It returns `s` repeated `n` times. For `n` of `0` or less, return `""`.

Use a `strings.Builder`, and call `Grow` before the loop with the total length, so the builder allocates memory once instead of growing on every write. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/strings-runes-bytes/15-repeat-builder
```

The tests fail until you implement the function.

## Hints

- `var sb strings.Builder`, then `sb.WriteString(s)` in a loop, does the work.
- `sb.Grow(len(s) * n)` reserves the space up front. It is an optimisation, not a requirement.
- `strings.Repeat` exists in the standard library. Write your own here to practise the builder.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- A builder collects writes into one buffer. Repeated `s += ...` would copy the growing string on each step, which is slow for large `n`.
- `Grow` tells the builder the final size, so it allocates the buffer once.
- The `n <= 0` check comes first, so the loop and the `Grow` size never see a negative count.

```go
func Repeat(s string, n int) string {
	if n <= 0 {
		return ""
	}
	var sb strings.Builder
	sb.Grow(len(s) * n)
	for range n {
		sb.WriteString(s)
	}
	return sb.String()
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/strings-runes-bytes/15-repeat-builder`.

</details>
