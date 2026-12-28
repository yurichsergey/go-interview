//go:build !solution

package exercise

// Group makes sure that concurrent calls with the same key run the function only
// once. A caller that arrives while the function is running waits for it and gets the
// same result. The zero value is ready to use.
type Group struct{}

// Do returns the result of fn for key. If another call with the same key is already
// running, Do waits for it and returns its result, and fn is not run again.
func (g *Group) Do(key string, fn func() int) int {
	// TODO: implement
	return fn()
}
