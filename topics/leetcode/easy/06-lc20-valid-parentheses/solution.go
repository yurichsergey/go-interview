//go:build solution

package exercise

// IsValid reports whether s, which holds only the characters ( ) [ ] { }, has every
// opening bracket closed by the same kind of bracket, in the right order. The empty
// string is valid.
func IsValid(s string) bool {
	closer := map[byte]byte{')': '(', ']': '[', '}': '{'}
	var stack []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if open, ok := closer[c]; ok {
			if len(stack) == 0 || stack[len(stack)-1] != open {
				return false
			}
			stack = stack[:len(stack)-1]
			continue
		}
		stack = append(stack, c)
	}
	return len(stack) == 0
}
