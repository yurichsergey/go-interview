# 16 — Flatten nested values

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/16-flatten-any) · [interfaces.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/16-flatten-any/interfaces.go) · [interfaces_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/16-flatten-any/interfaces_test.go)

## Task

Data from JSON or other dynamic sources often arrives as nested `[]any` values. In `interfaces.go`, implement:

- `Flatten(v any) []int` — return every `int` in `v`, in order, including those inside nested `[]any` values. Other types are ignored. If there are no ints, return `nil`.

For example, `Flatten([]any{1, []any{2, "x", []any{3}}, 4.5})` returns `[]int{1, 2, 3}`.

Do not change the signature.

## Run the tests

```bash
go test ./topics/interfaces/16-flatten-any
```

The tests fail until you implement the function.

## Hints

- Use a type switch on `v`. Handle `int` and `[]any`, and ignore everything else.
- For a `[]any`, call `Flatten` on each element and join the results.
- `append(out, more...)` adds all of `more` to `out`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The function is recursive. A nested `[]any` is handled by the same code that handles the outer one, so the depth is not limited.
- A type switch sorts the value into one of the cases. Anything that is not an `int` or a `[]any` falls through and contributes nothing.
- The result stays `nil` when there are no ints, because `append` is only called when there is a value to add. `reflect.DeepEqual` distinguishes `nil` from `[]int{}`, so the exact result matters.

```go
func Flatten(v any) []int {
	var out []int
	switch x := v.(type) {
	case int:
		out = append(out, x)
	case []any:
		for _, item := range x {
			out = append(out, Flatten(item)...)
		}
	}
	return out
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/interfaces/16-flatten-any`.

</details>
