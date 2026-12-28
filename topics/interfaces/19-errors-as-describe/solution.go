//go:build solution

package exercise

import "errors"

// NotFoundError is returned when a resource does not exist.
type NotFoundError struct {
	Resource string
}

// Error returns a message that names the resource.
func (e *NotFoundError) Error() string {
	return e.Resource + " not found"
}

// Describe returns a short description of err.
func Describe(err error) string {
	if err == nil {
		return "nil"
	}
	var nf *NotFoundError
	if errors.As(err, &nf) {
		return "missing " + nf.Resource
	}
	return "other: " + err.Error()
}
