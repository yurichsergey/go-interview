//go:build !solution

package exercise

import "errors"

// ErrMalformed is returned by UnRLE for input that is not valid run-length code.
var ErrMalformed = errors.New("malformed run-length input")

// RLE encodes s, which must hold only the letters a to z. Each run of the same
// letter becomes its length followed by the letter, so "aaab" is "3a1b". The
// length can have several digits, so 12 a's become "12a".
func RLE(s string) string {
	// TODO: implement
	return ""
}

// UnRLE decodes the output of RLE. It returns ErrMalformed when a count is missing
// or the input ends in the middle of a pair.
func UnRLE(s string) (string, error) {
	// TODO: implement
	return "", nil
}
