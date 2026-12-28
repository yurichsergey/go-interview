//go:build !solution

package exercise

// FirstError runs every task at the same time, and waits for all of them. It returns
// one of the errors that the tasks returned, or nil when every task succeeded. Which
// error comes back is not fixed when several tasks fail.
func FirstError(tasks []func() error) error {
	// TODO: implement
	return nil
}
