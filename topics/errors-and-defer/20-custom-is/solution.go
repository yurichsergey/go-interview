//go:build solution

package exercise

import "fmt"

// StatusError is an error that carries an HTTP-style status code.
type StatusError struct {
	Code int
	Msg  string
}

// Error returns the code and message, for example "404 not found".
func (e StatusError) Error() string {
	return fmt.Sprintf("%d %s", e.Code, e.Msg)
}

// Is reports whether target matches e for errors.Is. The target must be a
// StatusError. It matches when its Code is 0, which means any code, or when its
// Code equals e.Code. Any other target does not match.
func (e StatusError) Is(target error) bool {
	t, ok := target.(StatusError)
	return ok && (t.Code == 0 || t.Code == e.Code)
}
