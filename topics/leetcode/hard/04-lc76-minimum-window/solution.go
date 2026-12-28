//go:build solution

package exercise

// MinWindow returns the shortest substring of s that contains every byte of t, counting
// repeats. If there is more than one shortest window, return the first. If no window
// exists, return "". Use only the ASCII bytes of the inputs.
func MinWindow(s, t string) string {
	var need [256]int
	for i := 0; i < len(t); i++ {
		need[t[i]]++
	}
	missing := len(t)

	bestStart, bestLen := 0, -1
	left := 0
	for right := 0; right < len(s); right++ {
		if need[s[right]] > 0 {
			missing--
		}
		need[s[right]]--

		// Shrink from the left while the window still covers t.
		for missing == 0 {
			if bestLen == -1 || right-left+1 < bestLen {
				bestStart, bestLen = left, right-left+1
			}
			need[s[left]]++
			if need[s[left]] > 0 {
				missing++
			}
			left++
		}
	}
	if bestLen == -1 {
		return ""
	}
	return s[bestStart : bestStart+bestLen]
}
