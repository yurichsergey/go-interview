# 17 — Matrices are values

**Difficulty:** Hard · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/structs-and-methods/17-matrix-value-math) · [structs.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/17-matrix-value-math/structs.go) · [structs_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/structs-and-methods/17-matrix-value-math/structs_test.go)

## Task

A `Matrix` is a `[2][2]int` array. Arrays are values, so `a := b` copies all four numbers. In `structs.go`, implement:

- `(a Matrix) Mul(b Matrix) Matrix` — return the matrix product `a * b`. The product of `[[a b] [c d]]` and `[[e f] [g h]]` is `[[ae+bg af+bh] [ce+dg cf+dh]]`. Neither input may change.
- `Fib(n int) int` — return the `n`-th Fibonacci number, where `Fib(0) = 0` and `Fib(1) = 1`. For `n < 0`, return `0`. Use `Mul` and the matrix `[[1, 1], [1, 0]]`, raised to the power `n`.

Do not change the names or signatures.

## Run the tests

```bash
go test ./topics/structs-and-methods/17-matrix-value-math
```

The tests fail until you implement the functions.

## Hints

- Three nested loops over `0..1` give the product: `c[i][j] += a[i][k] * b[k][j]`.
- Start the power with the identity matrix `[[1, 0], [0, 1]]`, then multiply by the base `n` times.
- `Mul` must not change `a` or `b`. Build a new matrix and return it.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Because `Matrix` is an array, `Mul` receives copies of `a` and `b`. Writing into `c` (a new variable) never touches the inputs.
- `Fib` raises the base matrix to the power `n` one multiplication at a time. The top-right element of the result is `F(n)`. For `n = 0` the result is the identity, whose top-right is `0`.
- Go 1.22 lets you write `for range max(n, 0)`, which runs the loop `max(n, 0)` times. A negative `n` runs zero times, so `Fib` returns `0`.
- This is a plain loop, so it takes `n` steps. Fast doubling would need only about `log n` steps, but the matrix version shows the idea clearly.

```go
func (a Matrix) Mul(b Matrix) Matrix {
	var c Matrix
	for i := range 2 {
		for j := range 2 {
			for k := range 2 {
				c[i][j] += a[i][k] * b[k][j]
			}
		}
	}
	return c
}

func Fib(n int) int {
	result := Matrix{ {1, 0}, {0, 1} }
	base := Matrix{ {1, 1}, {1, 0} }
	for range max(n, 0) {
		result = result.Mul(base)
	}
	return result[0][1]
}
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/structs-and-methods/17-matrix-value-math`.

</details>
