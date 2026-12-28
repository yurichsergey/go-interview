//go:build solution

package exercise

import "sync"

// Group runs functions in goroutines and waits for all of them, like
// golang.org/x/sync/errgroup without the context. The zero value is ready to
// use.
type Group struct {
	wg      sync.WaitGroup
	errOnce sync.Once
	err     error
}

// Go runs f in a new goroutine.
func (g *Group) Go(f func() error) {
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		if err := f(); err != nil {
			// Only the first error is kept. Once makes sure the write happens once.
			g.errOnce.Do(func() {
				g.err = err
			})
		}
	}()
}

// Wait waits for every function started with Go to finish. It returns the
// first error reported (the one from the function that failed first in time),
// or nil if none failed. Wait must still wait for all the functions, even after
// one has failed.
func (g *Group) Wait() error {
	g.wg.Wait()
	return g.err
}
