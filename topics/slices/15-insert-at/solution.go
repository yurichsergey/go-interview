//go:build solution

package exercise

// InsertAt inserts v at index i, shifting the following elements right.
// Assume 0 <= i <= len(s). Return the new slice.
func InsertAt(s []int, i int, v int) []int {
	s = append(s, 0)
	copy(s[i+1:], s[i:])
	s[i] = v
	return s
}
