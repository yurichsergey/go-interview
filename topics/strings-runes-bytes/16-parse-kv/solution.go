//go:build solution

package exercise

import "strings"

// ParseKV splits line at its first "=". The key and the value are trimmed of
// spaces. ok is false when there is no "=", or when the key is empty after
// trimming. In that case key and value are both "".
func ParseKV(line string) (key, value string, ok bool) {
	before, after, found := strings.Cut(line, "=")
	key = strings.TrimSpace(before)
	value = strings.TrimSpace(after)
	if !found || key == "" {
		return "", "", false
	}
	return key, value, true
}
