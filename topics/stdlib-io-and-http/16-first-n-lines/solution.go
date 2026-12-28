//go:build solution

package exercise

import (
	"bufio"
	"io"
)

// FirstN returns up to n lines from r, without their newlines. It stops reading once
// it has n lines. If r has fewer lines, it returns them all. For n of 0 or less it
// returns an empty result.
func FirstN(r io.Reader, n int) ([]string, error) {
	var lines []string
	if n <= 0 {
		return lines, nil
	}
	s := bufio.NewScanner(r)
	for s.Scan() {
		lines = append(lines, s.Text())
		if len(lines) == n {
			break
		}
	}
	return lines, s.Err()
}
