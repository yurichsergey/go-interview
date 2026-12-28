# 17 — Currying a three-argument function

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/closures-and-functions/17-curry3) · [closures.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/17-curry3/closures.go) · [closures_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/closures-and-functions/17-curry3/closures_test.go)

## Task

Currying turns `f(a, b, c)` into `f(a)(b)(c)`, where each step takes one argument and returns a function. In `closures.go`, implement `Curry3(f func(a, b, c int) int) func(int) func(int) func(int) int`.

- `Curry3(f)(a)` returns a function that takes `b`.
- That function returns a function that takes `c`.
- The last function calls `f(a, b, c)` with all three values, in order.
- Each step captures the values it has been given, so a partial result can be stored and reused.

Do not change the name or signature.

## Run the tests

```bash
go test ./topics/closures-and-functions/17-curry3
```

The tests fail until you implement the function.

## Hints

- Write three nested closures, one per argument. Each one captures the arguments before it.
- The innermost closure has all three values, so it can call `f`.
- A partial result, such as `Curry3(f)(2)(3)`, is a function you can call many times with different last arguments.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each closure captures one argument, so by the time the innermost function runs, `a`, `b` and `c` are all available.
- `Curry3` does not call `f` until all three arguments are given, so a partial application costs nothing until the end.
- Currying lets you create specialised functions, such as "multiply by 2 and then by 3", from one general function.

```go
func Curry3(f func(a, b, c int) int) func(int) func(int) func(int) int {
	return func(a int) func(int) func(int) int {
		return func(b int) func(int) int {
			return func(c int) int {
				return f(a, b, c)
			}
		}
	}
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/closures-and-functions/17-curry3`.

</details>
