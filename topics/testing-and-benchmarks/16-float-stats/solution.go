//go:build solution

package exercise

// Stats returns the smallest value, the largest value and the mean of xs. For an
// empty slice all three results are 0.
func Stats(xs []float64) (min, max, mean float64) {
	if len(xs) == 0 {
		return 0, 0, 0
	}
	min, max = xs[0], xs[0]
	sum := 0.0
	for _, x := range xs {
		if x < min {
			min = x
		}
		if x > max {
			max = x
		}
		sum += x
	}
	return min, max, sum / float64(len(xs))
}
