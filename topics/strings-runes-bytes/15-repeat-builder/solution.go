//go:build solution

package exercise

import "strings"

// Repeat returns s repeated n times. For n of 0 or less, it returns "". Use a
// strings.Builder, and call Grow first, so the builder allocates once.
func Repeat(s string, n int) string {
	if n <= 0 {
		return ""
	}
	var sb strings.Builder
	sb.Grow(len(s) * n)
	for range n {
		sb.WriteString(s)
	}
	return sb.String()
}
