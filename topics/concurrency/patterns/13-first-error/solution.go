//go:build solution

package exercise

import "sync"

// FirstError runs every task at the same time, and waits for all of them. It returns
// one of the errors that the tasks returned, or nil when every task succeeded. Which
// error comes back is not fixed when several tasks fail.
func FirstError(tasks []func() error) error {
	var (
		mu       sync.Mutex
		firstErr error
		wg       sync.WaitGroup
	)
	for _, task := range tasks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := task(); err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return firstErr
}
