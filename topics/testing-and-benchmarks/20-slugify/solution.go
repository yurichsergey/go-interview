//go:build solution

package exercise

import "strings"

// Slugify turns a title into a URL slug. It lowercases ASCII letters, keeps ASCII
// digits, and turns each run of any other characters into one "-". Leading and
// trailing "-" are removed. For example, "Hello, World! 2024" becomes
// "hello-world-2024".
func Slugify(title string) string {
	var sb strings.Builder
	dash := false
	for i := 0; i < len(title); i++ {
		c := title[i]
		switch {
		case c >= 'A' && c <= 'Z':
			sb.WriteByte(c + ('a' - 'A'))
			dash = false
		case (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9'):
			sb.WriteByte(c)
			dash = false
		default:
			if !dash && sb.Len() > 0 {
				sb.WriteByte('-')
			}
			dash = true
		}
	}
	return strings.TrimSuffix(sb.String(), "-")
}
