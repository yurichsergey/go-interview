# 11 — Repeat a function with a closure

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/11-repeat-func) · [closures.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/11-repeat-func/closures.go) · [closures_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/11-repeat-func/closures_test.go)

## Task

In `closures.go`, implement `Repeat(f func(int) int, n int) func(int) int`. It returns a new function. Calling that function with `x` applies `f` to `x` a total of `n` times.

- `Repeat(double, 3)(1)` is `8`, because `1` becomes `2`, then `4`, then `8`.
- For `n` of `0` or less, the returned function gives back its argument unchanged.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/closures-and-functions/11-repeat-func
```

The tests fail until you implement the function.

## Hints

- Return a closure. It captures `f` and `n`, and it loops over `n` inside the call.
- Apply `f` to `x` in the loop and store the result back in `x`.
- For `n <= 0`, `range n` runs zero times, so the loop does nothing.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- `Repeat` returns a function, so it does not run `f` until the result is called. The `n` and `f` it needs are kept by the closure.
- The loop feeds each result into the next call, so the output of one step is the input of the next.
- `range n` with a negative `n` runs zero times, so no special case is needed for the identity behaviour.

```go
func Repeat(f func(int) int, n int) func(int) int {
	return func(x int) int {
		for range n {
			x = f(x)
		}
		return x
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/closures-and-functions/11-repeat-func`.

</details>
