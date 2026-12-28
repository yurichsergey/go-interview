//go:build solution

package exercise

// Trap returns how much rain water the bars in height can hold. Bar i has width 1 and
// height height[i]. Water settles in a dip only up to the lower of the tallest bars on
// its two sides. Run in O(n) time with O(1) extra space.
func Trap(height []int) int {
	i, j := 0, len(height)-1
	leftMax, rightMax := 0, 0
	water := 0
	for i < j {
		if height[i] < height[j] {
			// The right side has a bar at least as tall as height[j], so the water over
			// bar i is limited by leftMax alone.
			leftMax = max(leftMax, height[i])
			water += leftMax - height[i]
			i++
		} else {
			rightMax = max(rightMax, height[j])
			water += rightMax - height[j]
			j--
		}
	}
	return water
}
