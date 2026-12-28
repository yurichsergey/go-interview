//go:build !solution

package exercise

// Counter is a counter that is safe for concurrent use. Its zero value is a
// counter at 0.
type Counter struct{}

// Inc adds 1 to the counter.
func (c *Counter) Inc() {
	// TODO: implement
}

// Value returns the current count.
func (c *Counter) Value() int {
	// TODO: implement
	return 0
}
