//go:build !solution

package exercise

// ParallelMap returns a new slice where result[i] = f(in[i]). It calls f in
// one goroutine per element, and the result keeps the order of in. For an
// empty in it returns an empty, non-nil slice.
func ParallelMap(in []int, f func(int) int) []int {
	// TODO: implement
	return nil
}
