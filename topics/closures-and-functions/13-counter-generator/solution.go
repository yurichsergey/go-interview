//go:build solution

package exercise

// NewCounter returns a function that returns start on its first call, and one more
// on each later call. Each counter returned by NewCounter has its own state.
func NewCounter(start int) func() int {
	n := start
	return func() int {
		v := n
		n++
		return v
	}
}
