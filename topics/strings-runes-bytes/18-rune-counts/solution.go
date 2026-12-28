//go:build solution

package exercise

// RuneCounts returns how many times each character (rune) occurs in s. The map is
// never nil, so for an empty string it is an empty map.
func RuneCounts(s string) map[rune]int {
	counts := make(map[rune]int)
	for _, r := range s {
		counts[r]++
	}
	return counts
}
