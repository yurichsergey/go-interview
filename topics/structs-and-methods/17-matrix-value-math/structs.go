//go:build !solution

package exercise

// Matrix is a 2x2 matrix of ints. It is an array, so assigning a Matrix copies
// all four elements.
type Matrix [2][2]int

// Mul returns the matrix product a * b. Neither a nor b changes.
func (a Matrix) Mul(b Matrix) Matrix {
	// TODO: implement
	return Matrix{}
}

// Fib returns the n-th Fibonacci number: Fib(0) = 0, Fib(1) = 1, Fib(2) = 1, and so
// on. For n < 0 it returns 0.
//
// Hint: the matrix {{1, 1}, {1, 0}} raised to the power n has F(n) in its top-right
// corner.
func Fib(n int) int {
	// TODO: implement
	return 0
}
