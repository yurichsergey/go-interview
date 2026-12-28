# 16 — A variadic function with a required argument

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/16-min-variadic) · [closures.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/16-min-variadic/closures.go) · [closures_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/16-min-variadic/closures_test.go)

## Task

In `closures.go`, implement `MinOf(first int, rest ...int) int`. It returns the smallest of `first` and the values in `rest`.

- The first argument is required, so a call always has a value to compare.
- `MinOf(5)` is `5`, and `MinOf(4, -2, 9)` is `-2`.
- Do not change the name or signature.

## Run the tests

```bash
go test ./topics/closures-and-functions/16-min-variadic
```

The tests fail until you implement the function.

## Hints

- Start with `m := first`, then compare each value in `rest` with `m`.
- `range rest` gives the values. `rest` is an ordinary slice inside the function.
- The test calls the function with `args[1:]...`, which passes the rest of a slice as the variadic values.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Making `first` a separate, required parameter means the function can never be called with no values. The variadic part is optional.
- Inside the function, `rest` is a slice, so `range` walks it like any other.
- This pattern (one required argument, then variadic ones) is common in the standard library, for example in `strings.NewReplacer` and `path.Join`.

```go
func MinOf(first int, rest ...int) int {
	m := first
	for _, v := range rest {
		if v < m {
			m = v
		}
	}
	return m
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/closures-and-functions/16-min-variadic`.

</details>
