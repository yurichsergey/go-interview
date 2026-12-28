//go:build solution

package exercise

import "sync"

// WaitAll runs every function in its own goroutine and returns only after all
// of them have finished. With no functions it returns at once.
func WaitAll(fns ...func()) {
	var wg sync.WaitGroup
	for _, fn := range fns {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fn()
		}()
	}
	wg.Wait()
}
