//go:build solution

package exercise

import "fmt"

// Num is a number literal.
type Num struct {
	Value int
}

// Add is the sum of two expressions.
type Add struct {
	Left, Right any
}

// Mul is the product of two expressions.
type Mul struct {
	Left, Right any
}

// Eval evaluates an expression tree. Each node is a Num, an Add or a Mul,
// stored as a value (not a pointer). Left and Right may be any of these.
// Eval returns an error for any other type, including at a nested node.
func Eval(e any) (int, error) {
	switch x := e.(type) {
	case Num:
		return x.Value, nil
	case Add:
		l, r, err := evalPair(x.Left, x.Right)
		return l + r, err
	case Mul:
		l, r, err := evalPair(x.Left, x.Right)
		return l * r, err
	default:
		return 0, fmt.Errorf("unknown expression %T", e)
	}
}

// evalPair evaluates both operands and returns the first error it finds.
func evalPair(left, right any) (int, int, error) {
	l, err := Eval(left)
	if err != nil {
		return 0, 0, err
	}
	r, err := Eval(right)
	if err != nil {
		return 0, 0, err
	}
	return l, r, nil
}
