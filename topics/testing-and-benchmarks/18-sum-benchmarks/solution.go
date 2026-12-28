//go:build solution

package exercise

// Sum returns the total of xs. For an empty slice it returns 0.
func Sum(xs []int) int {
	total := 0
	for _, x := range xs {
		total += x
	}
	return total
}
