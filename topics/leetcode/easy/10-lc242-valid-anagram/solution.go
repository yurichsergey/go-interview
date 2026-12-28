//go:build solution

package exercise

// IsAnagram reports whether t uses exactly the same letters as s, with the same counts,
// in any order. Two empty strings are anagrams.
func IsAnagram(s, t string) bool {
	if len(s) != len(t) {
		return false
	}
	var counts [256]int
	for i := 0; i < len(s); i++ {
		counts[s[i]]++
		counts[t[i]]--
	}
	for _, c := range counts {
		if c != 0 {
			return false
		}
	}
	return true
}
