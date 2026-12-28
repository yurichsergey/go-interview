# 06 — Describe with a type switch

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/interfaces/06-describe-with-type-switch) · [interfaces.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/06-describe-with-type-switch/interfaces.go) · [interfaces_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/interfaces/06-describe-with-type-switch/interfaces_test.go)

## Task

A type switch picks a branch by the dynamic type of an `any` value. In `interfaces.go`, implement:

- `Describe(v any) string`, with these results:
  - `nil` gives `"nil"`.
  - an `int` gives `"int: N"`, for example `"int: 3"`.
  - a `string` gives `"string: "` followed by the value quoted with `%q`, for example `string: "go"`.
  - a `[]int` gives `"[]int with N elements"`.
  - anything else gives `"other"`.

Note that `[]string` and `float64` are "other". A type switch matches exact types only.

## Run the tests

```bash
go test ./topics/interfaces/06-describe-with-type-switch
```

The tests fail until you implement the function.

## Hints

- Write `switch x := v.(type)`. In each `case`, `x` has that case's type.
- `case nil:` matches an `any` that holds no value.
- `%q` quotes a string, and `%d` formats an int.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- In a type switch, `x` has the type of the matching case. You do not need an assertion in each branch.
- `case nil` is needed because `nil` has no dynamic type, so no other `case` matches it.
- Order matters only when two cases can match the same value. Here each case is a different concrete type, so the order does not change the result.

```go
func Describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int: %d", x)
	case string:
		return fmt.Sprintf("string: %q", x)
	case []int:
		return fmt.Sprintf("[]int with %d elements", len(x))
	default:
		return "other"
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/interfaces/06-describe-with-type-switch`.

</details>
