//go:build solution

package exercise

// Reverse returns s with its characters in reverse order. It works on runes, so
// multi-byte characters such as "é" and "日本語" stay whole. An empty string
// returns an empty string.
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}
