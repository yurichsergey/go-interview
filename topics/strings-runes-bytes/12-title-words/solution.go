//go:build solution

package exercise

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// TitleWords upper-cases the first letter of each word. Words are separated by
// spaces. An empty piece between two spaces stays empty, so double spaces are
// kept. Only the first character of each word changes. The rest of the word is
// unchanged, so "hELLO" becomes "HELLO".
func TitleWords(s string) string {
	words := strings.Split(s, " ")
	for i, w := range words {
		if w == "" {
			continue
		}
		r, size := utf8.DecodeRuneInString(w)
		words[i] = string(unicode.ToUpper(r)) + w[size:]
	}
	return strings.Join(words, " ")
}
