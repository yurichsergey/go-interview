//go:build solution

package exercise

// IndexOf returns the index of the first occurrence of x in s,
// or -1 if x is not present.
func IndexOf(s []int, x int) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return -1
}

// Contains reports whether x is present in s.
func Contains(s []int, x int) bool {
	return IndexOf(s, x) >= 0
}
