//go:build solution

package exercise

// Merge returns a new map with the entries of a and b. When a key is in both,
// the value from b wins. Neither input is changed. Nil inputs are treated as
// empty.
func Merge(a, b map[string]int) map[string]int {
	out := make(map[string]int, len(a)+len(b))
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}
