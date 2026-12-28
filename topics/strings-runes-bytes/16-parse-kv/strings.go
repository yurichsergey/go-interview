//go:build !solution

package exercise

// ParseKV splits line at its first "=". The key and the value are trimmed of
// spaces. ok is false when there is no "=", or when the key is empty after
// trimming. In that case key and value are both "".
func ParseKV(line string) (key, value string, ok bool) {
	// TODO: implement
	return "", "", false
}
