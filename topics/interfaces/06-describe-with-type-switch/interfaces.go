//go:build !solution

package exercise

// Describe returns a short text description of v:
//
//   - nil                       -> "nil"
//   - int                       -> "int: " followed by the number, e.g. "int: 3"
//   - string                    -> "string: " followed by the value quoted with %q, e.g. `string: "go"`
//   - []int                     -> "[]int with N elements", where N is the length
//   - anything else             -> "other"
func Describe(v any) string {
	// TODO: implement
	return ""
}
