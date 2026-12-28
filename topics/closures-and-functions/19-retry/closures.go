//go:build !solution

package exercise

// Retry calls f until it returns nil or until it has been called attempts times,
// whichever comes first. It always calls f at least once, even when attempts is 0
// or less. It returns nil if f succeeded, or the error from the last call.
func Retry(attempts int, f func() error) error {
	// TODO: implement
	return nil
}
