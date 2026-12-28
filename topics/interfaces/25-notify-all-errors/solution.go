//go:build solution

package exercise

import "errors"

// Notifier sends a message to one destination, such as email or SMS.
type Notifier interface {
	Notify(msg string) error
}

// NotifyAll sends msg through every notifier, in order.
//
// A failure must not stop the others. NotifyAll sends to all of them and
// returns every error joined with errors.Join, so callers can check each one
// with errors.Is. If every notifier succeeds, it returns nil.
func NotifyAll(ns []Notifier, msg string) error {
	var errs []error
	for _, n := range ns {
		if err := n.Notify(msg); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
