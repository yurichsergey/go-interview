//go:build !solution

package exercise

// ParseAll parses each string in inputs as an int, in order. It returns the values
// that parsed, in order, and the parse errors joined with errors.Join.
//
// Each parse error is wrapped with "item <i>", where i is the index in inputs. The
// wrapping uses %w, so errors.Is(err, strconv.ErrSyntax) still works. When every
// input parses, the error is nil.
func ParseAll(inputs []string) ([]int, error) {
	// TODO: implement
	return nil, nil
}
