//go:build solution

package exercise

// Matrix is a 2x2 matrix of ints. It is an array, so assigning a Matrix copies
// all four elements.
type Matrix [2][2]int

// Mul returns the matrix product a * b. Neither a nor b changes.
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

// Fib returns the n-th Fibonacci number: Fib(0) = 0, Fib(1) = 1, Fib(2) = 1, and so
// on. For n < 0 it returns 0.
//
// Hint: the matrix {{1, 1}, {1, 0}} raised to the power n has F(n) in its top-right
// corner.
func Fib(n int) int {
	result := Matrix{{1, 0}, {0, 1}}
	base := Matrix{{1, 1}, {1, 0}}
	for range max(n, 0) {
		result = result.Mul(base)
	}
	return result[0][1]
}
