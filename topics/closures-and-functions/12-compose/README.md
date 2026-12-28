# 12 — Compose functions in order

**Difficulty:** Medium · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/12-compose) · [closures.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/12-compose/closures.go) · [closures_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/12-compose/closures_test.go)

## Task

In `closures.go`, implement `Compose(fs ...func(int) int) func(int) int`. It returns a function that applies every function in `fs`, from left to right. The output of one is the input of the next.

- `Compose(addOne, double)(3)` is `8`: `3 + 1 = 4`, then `4 * 2 = 8`.
- `Compose(double, addOne)(3)` is `7`: `3 * 2 = 6`, then `6 + 1 = 7`.
- With no functions, the result returns its argument unchanged.

The order matters. Do not change the name or signature.

## Run the tests

```bash
go test ./topics/closures-and-functions/12-compose
```

The tests fail until you implement the function.

## Hints

- The returned closure captures `fs`. Loop over it inside the call.
- Start with `x` as the input, and set `x = f(x)` for each function.
- `range fs` gives the functions in the order they were passed in, which is the order they must run.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The variadic `fs` is a slice, so the closure can loop over it, and the functions run in the order they were given.
- Each function's result is stored back in `x`, which becomes the next input.
- No special case is needed for zero functions: the loop does nothing, and `x` is returned unchanged.

```go
func Compose(fs ...func(int) int) func(int) int {
	return func(x int) int {
		for _, f := range fs {
			x = f(x)
		}
		return x
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/closures-and-functions/12-compose`.

</details>
