//go:build solution

package exercise

import (
	"context"
	"sync"
)

// Gather runs every function in its own goroutine, and gives each one a
// context. When a function returns an error, Gather cancels that context, so
// the others can stop early. Gather waits for all the functions to return.
//
// The result slice has one entry per function, in order: results[i] is the
// value returned by fns[i], or 0 if it returned an error. The returned error
// is the first one reported, in time order, or nil if every function succeeded.
func Gather(ctx context.Context, fns ...func(context.Context) (int, error)) ([]int, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make([]int, len(fns)) // each goroutine writes only its own element
	var firstErr error
	var once sync.Once

	var wg sync.WaitGroup
	for i, fn := range fns {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := fn(ctx)
			if err != nil {
				// Record the error before cancelling, so the others cannot
				// report their cancel error first.
				once.Do(func() { firstErr = err })
				cancel()
				return
			}
			results[i] = v
		}()
	}
	wg.Wait()
	return results, firstErr
}
