//go:build solution

package exercise

import "fmt"

// SafeClose closes ch. Instead of panicking, it returns an error when ch is nil or
// already closed. It returns nil after a successful close.
func SafeClose(ch chan int) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("close: %v", r)
		}
	}()
	close(ch)
	return nil
}
