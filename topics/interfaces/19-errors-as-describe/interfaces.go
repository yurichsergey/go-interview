//go:build !solution

package exercise

// NotFoundError is returned when a resource does not exist.
type NotFoundError struct {
	Resource string
}

// Error returns a message that names the resource.
func (e *NotFoundError) Error() string {
	return e.Resource + " not found"
}

// Describe returns a short description of err:
//
//   - nil                                  -> "nil"
//   - a *NotFoundError, possibly wrapped   -> "missing " followed by the resource name
//   - any other error                      -> "other: " followed by err.Error()
//
// Use errors.As so that wrapped errors are found too.
func Describe(err error) string {
	// TODO: implement
	return ""
}
