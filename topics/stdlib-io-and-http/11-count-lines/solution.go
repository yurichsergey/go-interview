//go:build solution

package exercise

import (
	"bufio"
	"io"
)

// CountLines returns the number of lines in r. A last line without a newline still
// counts. An empty reader has 0 lines. If reading fails, it returns the error.
func CountLines(r io.Reader) (int, error) {
	s := bufio.NewScanner(r)
	n := 0
	for s.Scan() {
		n++
	}
	return n, s.Err()
}
