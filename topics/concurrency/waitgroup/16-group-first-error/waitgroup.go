//go:build !solution

package exercise

// Group runs functions in goroutines and waits for all of them, like
// golang.org/x/sync/errgroup without the context. The zero value is ready to
// use.
type Group struct {
}

// Go runs f in a new goroutine.
func (g *Group) Go(f func() error) {
	// TODO: implement
}

// Wait waits for every function started with Go to finish. It returns the
// first error reported (the one from the function that failed first in time),
// or nil if none failed. Wait must still wait for all the functions, even after
// one has failed.
func (g *Group) Wait() error {
	// TODO: implement
	return nil
}
