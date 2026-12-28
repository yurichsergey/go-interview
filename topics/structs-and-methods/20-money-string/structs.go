//go:build !solution

package exercise

// Cents is an amount of money in cents. Negative values are debts.
type Cents int64

// String formats c as dollars and cents: 105 is "$1.05", 0 is "$0.00", and -250
// is "-$2.50". Because it is a String method, fmt uses it when printing a Cents.
func (c Cents) String() string {
	// TODO: implement
	return ""
}
