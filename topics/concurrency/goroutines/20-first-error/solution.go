//go:build solution

package exercise

import "sync"

// FirstError runs every task in its own goroutine and waits for all of them.
// It returns the first error reported, in time order: the error of the task
// that failed first. It returns nil if every task succeeded or there are no
// tasks.
//
// FirstError must not return before every task has finished, even after it
// has seen an error. Otherwise the other tasks would keep running in the
// background.
func FirstError(tasks []func() error) error {
	// The buffer has room for every possible error, so no goroutine blocks on send.
	errs := make(chan error, len(tasks))

	var wg sync.WaitGroup
	for _, task := range tasks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := task(); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)

	// The channel is closed and empty when there were no errors, and the
	// receive then returns nil.
	return <-errs
}
