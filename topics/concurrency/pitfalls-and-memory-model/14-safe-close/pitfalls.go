//go:build !solution

package exercise

// SafeClose closes ch. Instead of panicking, it returns an error when ch is nil or
// already closed. It returns nil after a successful close.
func SafeClose(ch chan int) (err error) {
	// TODO: implement
	return nil
}
