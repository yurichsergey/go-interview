//go:build solution

package exercise

// Sum reads values from in until in is closed, and returns their total.
// For a channel that is closed with no values, it returns 0.
func Sum(in <-chan int) int {
	total := 0
	for v := range in {
		total += v
	}
	return total
}
