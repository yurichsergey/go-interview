//go:build solution

package exercise

import "io"

// CountingWriter wraps an io.Writer and counts the bytes written through it.
type CountingWriter struct {
	W io.Writer
	N int // total bytes written so far
}

// Write writes p to W, adds the number of bytes written to N, and returns
// the same n and err that W returned.
func (c *CountingWriter) Write(p []byte) (int, error) {
	n, err := c.W.Write(p)
	c.N += n
	return n, err
}
