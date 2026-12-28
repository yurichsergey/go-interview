//go:build solution

package exercise

import "fmt"

// Describe returns a short text description of v.
func Describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int: %d", x)
	case string:
		return fmt.Sprintf("string: %q", x)
	case []int:
		return fmt.Sprintf("[]int with %d elements", len(x))
	default:
		return "other"
	}
}
