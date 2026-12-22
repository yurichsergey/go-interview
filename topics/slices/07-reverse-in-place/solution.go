//go:build solution

package exercise

// Reverse reverses the elements of s in place.
// It must not allocate a new slice.
func Reverse(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}
