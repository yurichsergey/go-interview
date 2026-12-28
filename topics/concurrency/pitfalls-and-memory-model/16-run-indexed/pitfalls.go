//go:build !solution

package exercise

// RunIndexed starts one goroutine per id, and each goroutine computes id*10. The
// result for ids[i] is at index i of the returned slice. Each goroutine must receive
// its id and its index as arguments, so that it does not depend on a shared loop
// variable.
func RunIndexed(ids []int) []int {
	// TODO: implement
	return nil
}
