//go:build solution

package exercise

import (
	"bufio"
	"io"
)

// WordCount returns the number of words in r. Words are separated by any white
// space, including newlines. An empty reader has 0 words. If reading fails, it
// returns the error.
func WordCount(r io.Reader) (int, error) {
	s := bufio.NewScanner(r)
	s.Split(bufio.ScanWords)
	n := 0
	for s.Scan() {
		n++
	}
	return n, s.Err()
}
