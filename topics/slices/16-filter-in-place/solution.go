//go:build solution

package exercise

// FilterInPlace keeps only the elements for which keep returns true,
// preserving their order. It must reuse the backing array of s and
// must not allocate a new one. Return the filtered slice.
func FilterInPlace(s []int, keep func(int) bool) []int {
	n := 0
	for _, v := range s {
		if keep(v) {
			s[n] = v
			n++
		}
	}
	return s[:n]
}
