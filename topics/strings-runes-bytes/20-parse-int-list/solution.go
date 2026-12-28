//go:build solution

package exercise

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseInts splits s on commas and parses each piece as an int. Spaces around each
// piece are ignored. An empty s gives nil and a nil error.
//
// If a piece is not a number, ParseInts returns a nil slice and an error. The error
// is "item <i>: <strconv error>", where i is the piece's index from 0, and it wraps
// the strconv error with %w, so errors.Is(err, strconv.ErrSyntax) works.
func ParseInts(s string) ([]int, error) {
	if s == "" {
		return nil, nil
	}
	parts := strings.Split(s, ",")
	out := make([]int, 0, len(parts))
	for i, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", i, err)
		}
		out = append(out, n)
	}
	return out, nil
}
