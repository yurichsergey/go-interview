//go:build solution

package exercise

import (
	"errors"
	"strconv"
	"strings"
)

// ErrMalformed is returned by UnRLE for input that is not valid run-length code.
var ErrMalformed = errors.New("malformed run-length input")

// RLE encodes s, which must hold only the letters a to z. Each run of the same
// letter becomes its length followed by the letter, so "aaab" is "3a1b". The
// length can have several digits, so 12 a's become "12a".
func RLE(s string) string {
	var sb strings.Builder
	for i := 0; i < len(s); {
		j := i
		for j < len(s) && s[j] == s[i] {
			j++
		}
		sb.WriteString(strconv.Itoa(j - i))
		sb.WriteByte(s[i])
		i = j
	}
	return sb.String()
}

// UnRLE decodes the output of RLE. It returns ErrMalformed when a count is missing
// or the input ends in the middle of a pair.
func UnRLE(s string) (string, error) {
	var sb strings.Builder
	count := 0
	hasCount := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= '0' && c <= '9' {
			count = count*10 + int(c-'0')
			hasCount = true
			continue
		}
		if !hasCount {
			return "", ErrMalformed
		}
		sb.WriteString(strings.Repeat(string(c), count))
		count = 0
		hasCount = false
	}
	if hasCount {
		return "", ErrMalformed
	}
	return sb.String(), nil
}
