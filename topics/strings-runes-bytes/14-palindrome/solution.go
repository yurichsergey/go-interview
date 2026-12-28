//go:build solution

package exercise

import "unicode"

// IsPalindrome reports whether s reads the same forwards and backwards. Only
// letters and digits count, and case does not matter, so "A man, a plan, a canal:
// Panama" is a palindrome. The empty string is a palindrome.
func IsPalindrome(s string) bool {
	var letters []rune
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			letters = append(letters, unicode.ToLower(r))
		}
	}
	for i, j := 0, len(letters)-1; i < j; i, j = i+1, j-1 {
		if letters[i] != letters[j] {
			return false
		}
	}
	return true
}
