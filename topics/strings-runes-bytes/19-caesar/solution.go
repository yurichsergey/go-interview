//go:build solution

package exercise

// Caesar shifts each ASCII letter in s by shift positions in the alphabet, wrapping
// from z to a and from Z to A. Case is kept. All other characters, including
// non-ASCII letters, are unchanged. shift can be negative or larger than 26.
func Caesar(s string, shift int) string {
	shift = ((shift % 26) + 26) % 26
	b := []byte(s)
	for i, c := range b {
		switch {
		case 'a' <= c && c <= 'z':
			b[i] = 'a' + (c-'a'+byte(shift))%26
		case 'A' <= c && c <= 'Z':
			b[i] = 'A' + (c-'A'+byte(shift))%26
		}
	}
	return string(b)
}
