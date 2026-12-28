//go:build solution

package exercise

// Truncate returns the first n characters (runes) of s. It never splits a
// character. If n is 0 or less, it returns "". If s has n characters or fewer, it
// returns s unchanged.
func Truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	count := 0
	for i := range s {
		if count == n {
			return s[:i]
		}
		count++
	}
	return s
}
