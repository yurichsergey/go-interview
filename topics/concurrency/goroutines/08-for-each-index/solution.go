//go:build solution

package exercise

import "sync"

// ForEachIndex calls f(i) for every i in [0, n). Each call runs in its own
// goroutine, so the calls may run in any order and at the same time.
// ForEachIndex returns only after all the calls have finished.
func ForEachIndex(n int, f func(i int)) {
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f(i)
		}()
	}
	wg.Wait()
}
