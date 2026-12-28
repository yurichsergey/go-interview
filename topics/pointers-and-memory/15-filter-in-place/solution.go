//go:build solution

package exercise

// FilterInPlace keeps the values of s for which keep returns true. It reuses the
// array of s, so it does not allocate, and it moves the kept values to the front.
// The returned slice is the kept part of s. Its values come out in their original
// order, and the array behind s changes too.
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
