//go:build solution

package exercise

// LongestUniqueSubstring returns the length, in runes, of the longest substring
// of s that has no repeated rune. For an empty string it returns 0.
func LongestUniqueSubstring(s string) int {
	last := make(map[rune]int) // rune -> index of its most recent occurrence
	best, start := 0, 0        // start is the left edge of the current window
	for i, r := range []rune(s) {
		if j, ok := last[r]; ok && j >= start {
			start = j + 1
		}
		last[r] = i
		if n := i - start + 1; n > best {
			best = n
		}
	}
	return best
}
