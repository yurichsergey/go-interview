//go:build !solution

package exercise

// RunAll runs every task in its own goroutine and waits for all of them. It
// returns one error per task, in task order: errs[i] is the error returned by
// tasks[i], or nil if it succeeded. RunAll never stops early, so every task
// runs even when some of them fail.
func RunAll(tasks []func() error) []error {
	// TODO: implement
	return nil
}
