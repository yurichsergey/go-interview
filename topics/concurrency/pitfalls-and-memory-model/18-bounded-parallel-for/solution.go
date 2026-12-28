//go:build solution

package exercise

import "sync"

// BoundedParallel calls f for every item, with at most limit calls running at the
// same time. It returns after every call has finished. A limit of 0 or less is
// treated as 1. Without a limit, a large input would start one goroutine per item at
// once, which can use too much memory.
func BoundedParallel(items []int, limit int, f func(int)) {
	if limit < 1 {
		limit = 1
	}
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for _, item := range items {
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer func() {
				<-sem
				wg.Done()
			}()
			f(item)
		}()
	}
	wg.Wait()
}
