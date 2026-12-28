//go:build !solution

package exercise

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
	// TODO: implement
	return 0, nil
}
