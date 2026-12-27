//go:build solution

package exercise

// WordCount returns how many times each word appears in words.
// For a nil or empty slice it returns an empty, non-nil map.
func WordCount(words []string) map[string]int {
	counts := make(map[string]int)
	for _, w := range words {
		counts[w]++
	}
	return counts
}
