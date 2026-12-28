//go:build solution

package exercise

import "fmt"

// SafeCall runs f. If f panics, SafeCall recovers the panic and returns an error
// whose message is "panic: " followed by the panic value. If f returns normally,
// SafeCall returns nil.
func SafeCall(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	f()
	return nil
}
