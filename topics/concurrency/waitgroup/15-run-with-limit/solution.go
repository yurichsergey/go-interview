//go:build solution

package exercise

import "sync"

// RunWithLimit runs the tasks concurrently, but never more than limit of them
// at the same time. It returns after every task has finished. limit is at
// least 1.
func RunWithLimit(tasks []func(), limit int) {
	// sem holds one value for each running task, so sending to it blocks when
	// limit tasks are already running.
	sem := make(chan struct{}, limit)

	var wg sync.WaitGroup
	for _, task := range tasks {
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			task()
		}()
	}
	wg.Wait()
}
