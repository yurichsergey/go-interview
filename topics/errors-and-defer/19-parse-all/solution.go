//go:build solution

package exercise

import (
	"errors"
	"fmt"
	"strconv"
)

// ParseAll parses each string in inputs as an int, in order. It returns the values
// that parsed, in order, and the parse errors joined with errors.Join.
//
// Each parse error is wrapped with "item <i>", where i is the index in inputs. The
// wrapping uses %w, so errors.Is(err, strconv.ErrSyntax) still works. When every
// input parses, the error is nil.
func ParseAll(inputs []string) ([]int, error) {
	var values []int
	var errs []error
	for i, s := range inputs {
		n, err := strconv.Atoi(s)
		if err != nil {
			errs = append(errs, fmt.Errorf("item %d: %w", i, err))
			continue
		}
		values = append(values, n)
	}
	return values, errors.Join(errs...)
}
