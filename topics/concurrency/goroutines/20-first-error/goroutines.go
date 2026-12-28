//go:build !solution

package exercise

// FirstError runs every task in its own goroutine and waits for all of them.
// It returns the first error reported, in time order: the error of the task
// that failed first. It returns nil if every task succeeded or there are no
// tasks.
//
// FirstError must not return before every task has finished, even after it
// has seen an error. Otherwise the other tasks would keep running in the
// background.
func FirstError(tasks []func() error) error {
	// TODO: implement
	return nil
}
