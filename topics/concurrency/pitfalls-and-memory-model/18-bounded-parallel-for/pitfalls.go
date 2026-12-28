//go:build !solution

package exercise

// BoundedParallel calls f for every item, with at most limit calls running at the
// same time. It returns after every call has finished. A limit of 0 or less is
// treated as 1. Without a limit, a large input would start one goroutine per item at
// once, which can use too much memory.
func BoundedParallel(items []int, limit int, f func(int)) {
	// TODO: implement
}
