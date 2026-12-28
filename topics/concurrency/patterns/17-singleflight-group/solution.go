//go:build solution

package exercise

import "sync"

// call is one in-flight run of a function, shared by every caller with its key.
type call struct {
	wg  sync.WaitGroup
	val int
}

// Group makes sure that concurrent calls with the same key run the function only
// once. A caller that arrives while the function is running waits for it and gets the
// same result. The zero value is ready to use.
type Group struct {
	mu    sync.Mutex
	calls map[string]*call
}

// Do returns the result of fn for key. If another call with the same key is already
// running, Do waits for it and returns its result, and fn is not run again.
func (g *Group) Do(key string, fn func() int) int {
	g.mu.Lock()
	if g.calls == nil {
		g.calls = make(map[string]*call)
	}
	if c, ok := g.calls[key]; ok {
		g.mu.Unlock()
		c.wg.Wait()
		return c.val
	}

	c := new(call)
	c.wg.Add(1)
	g.calls[key] = c
	g.mu.Unlock()

	c.val = fn()
	c.wg.Done()

	g.mu.Lock()
	delete(g.calls, key)
	g.mu.Unlock()
	return c.val
}
