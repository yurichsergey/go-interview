//go:build solution

package exercise

import "strings"

// JoinComma joins parts with ", " between them. For no parts it returns "".
func JoinComma(parts []string) string {
	var sb strings.Builder
	for i, p := range parts {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(p)
	}
	return sb.String()
}
