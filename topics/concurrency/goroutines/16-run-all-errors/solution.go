//go:build solution

package exercise

import "sync"

// RunAll runs every task in its own goroutine and waits for all of them. It
// returns one error per task, in task order: errs[i] is the error returned by
// tasks[i], or nil if it succeeded. RunAll never stops early, so every task
// runs even when some of them fail.
func RunAll(tasks []func() error) []error {
	errs := make([]error, len(tasks)) // each goroutine writes only its own element

	var wg sync.WaitGroup
	for i, task := range tasks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = task()
		}()
	}
	wg.Wait()
	return errs
}
