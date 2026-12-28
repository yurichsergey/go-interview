//go:build solution

package exercise

import (
	"errors"
	"io"
)

// CloseAll closes every closer in cs, in order. It does not stop at the first
// error: every closer is closed. It returns all the errors joined with
// errors.Join, or nil when every Close succeeded.
func CloseAll(cs ...io.Closer) error {
	var errs []error
	for _, c := range cs {
		if err := c.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
