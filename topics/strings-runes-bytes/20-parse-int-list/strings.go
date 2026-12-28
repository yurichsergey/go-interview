//go:build !solution

package exercise

// ParseInts splits s on commas and parses each piece as an int. Spaces around each
// piece are ignored. An empty s gives nil and a nil error.
//
// If a piece is not a number, ParseInts returns a nil slice and an error. The error
// is "item <i>: <strconv error>", where i is the piece's index from 0, and it wraps
// the strconv error with %w, so errors.Is(err, strconv.ErrSyntax) works.
func ParseInts(s string) ([]int, error) {
	// TODO: implement
	return nil, nil
}
