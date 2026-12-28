//go:build solution

package exercise

import "io"

// UpperReader wraps an io.Reader and converts ASCII lower-case letters to
// upper case. Other bytes are not changed.
type UpperReader struct {
	R io.Reader
}

// Read reads from R into p, upper-cases the bytes that were read, and returns
// the same n and err that R returned.
func (u UpperReader) Read(p []byte) (int, error) {
	n, err := u.R.Read(p)
	for i := 0; i < n; i++ {
		if 'a' <= p[i] && p[i] <= 'z' {
			p[i] -= 'a' - 'A'
		}
	}
	return n, err
}
