//go:build solution

package exercise

// DedupSorted removes adjacent duplicates from a sorted slice, in place.
// The order of the remaining elements is kept. Return the shortened slice.
// For example, [1 1 2 3 3] becomes [1 2 3].
func DedupSorted(s []int) []int {
	if len(s) == 0 {
		return s
	}
	n := 1
	for _, v := range s[1:] {
		if v != s[n-1] {
			s[n] = v
			n++
		}
	}
	return s[:n]
}
