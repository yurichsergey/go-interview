//go:build solution

package exercise

// ByteCounts returns how many times each byte value occurs in s. Element b of the
// result is the number of bytes in s equal to b.
func ByteCounts(s string) [256]int {
	var counts [256]int
	for i := range len(s) {
		counts[s[i]]++
	}
	return counts
}
