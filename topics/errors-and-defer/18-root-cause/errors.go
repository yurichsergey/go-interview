//go:build !solution

package exercise

// Root returns the innermost error in the chain of err. It follows errors.Unwrap
// until the error wraps nothing, and returns that error. For a nil err it returns nil.
func Root(err error) error {
	// TODO: implement
	return nil
}
