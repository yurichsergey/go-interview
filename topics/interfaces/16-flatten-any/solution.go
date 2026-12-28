//go:build solution

package exercise

// Flatten returns all the int values in v, in order. v can be an int, a
// []any that may contain more []any values, or any other type. Other types
// are ignored. If there are no ints, Flatten returns nil.
//
// Example: Flatten([]any{1, []any{2, "x", []any{3}}, 4.5}) returns []int{1, 2, 3}.
func Flatten(v any) []int {
	var out []int
	switch x := v.(type) {
	case int:
		out = append(out, x)
	case []any:
		for _, item := range x {
			out = append(out, Flatten(item)...)
		}
	}
	return out
}
