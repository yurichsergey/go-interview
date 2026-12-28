//go:build !solution

package exercise

import "io"

// FirstN returns up to n lines from r, without their newlines. It stops reading once
// it has n lines. If r has fewer lines, it returns them all. For n of 0 or less it
// returns an empty result.
func FirstN(r io.Reader, n int) ([]string, error) {
	// TODO: implement
	return nil, nil
}
