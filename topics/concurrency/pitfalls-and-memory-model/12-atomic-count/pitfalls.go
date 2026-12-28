//go:build !solution

package exercise

// AtomicCount adds 1 to a shared counter n times, using workers goroutines. It returns
// the final count, which is n. A plain int counter would race, so use an atomic type.
// A workers value of 0 or less is treated as 1.
func AtomicCount(n, workers int) int64 {
	// TODO: implement
	return 0
}
