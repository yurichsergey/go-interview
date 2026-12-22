//go:build solution

package exercise

// RemoveAt removes the element at index i and keeps the order of the others.
// Assume 0 <= i < len(s). Return the shortened slice.
func RemoveAt(s []int, i int) []int {
	return append(s[:i], s[i+1:]...)
}

// RemoveAtUnordered removes the element at index i by moving the last
// element into its place. The order of the other elements may change.
// Assume 0 <= i < len(s). Return the shortened slice.
func RemoveAtUnordered(s []int, i int) []int {
	last := len(s) - 1
	s[i] = s[last]
	return s[:last]
}
