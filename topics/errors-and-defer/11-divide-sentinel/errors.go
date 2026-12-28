//go:build !solution

package exercise

import "errors"

// ErrDivideByZero is returned by Divide when the divisor is 0.
var ErrDivideByZero = errors.New("divide by zero")

// Divide returns a / b. If b is 0, it returns 0 and ErrDivideByZero.
func Divide(a, b int) (int, error) {
	// TODO: implement
	return 0, nil
}
