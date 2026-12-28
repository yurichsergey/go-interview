//go:build solution

package exercise

// MaxArea returns the largest area of water that two vertical lines can hold. Line i
// is at x = i and has height height[i]. The water is bounded by the shorter line and
// the distance between the two lines.
func MaxArea(height []int) int {
	best := 0
	i, j := 0, len(height)-1
	for i < j {
		h := min(height[i], height[j])
		best = max(best, h*(j-i))
		// The shorter line limits the area, and no narrower pair can beat it with the
		// same height, so move past it.
		if height[i] < height[j] {
			i++
		} else {
			j--
		}
	}
	return best
}
