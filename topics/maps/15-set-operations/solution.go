//go:build solution

package exercise

// Union returns a new set with every element of a or b.
// Neither input is changed. Nil inputs are treated as empty.
func Union(a, b map[int]struct{}) map[int]struct{} {
	out := make(map[int]struct{}, len(a)+len(b))
	for k := range a {
		out[k] = struct{}{}
	}
	for k := range b {
		out[k] = struct{}{}
	}
	return out
}

// Intersect returns a new set with the elements that are in both a and b.
// Neither input is changed. Nil inputs are treated as empty.
func Intersect(a, b map[int]struct{}) map[int]struct{} {
	out := make(map[int]struct{})
	for k := range a {
		if _, ok := b[k]; ok {
			out[k] = struct{}{}
		}
	}
	return out
}

// Diff returns a new set with the elements that are in a but not in b.
// Neither input is changed. Nil inputs are treated as empty.
func Diff(a, b map[int]struct{}) map[int]struct{} {
	out := make(map[int]struct{})
	for k := range a {
		if _, ok := b[k]; !ok {
			out[k] = struct{}{}
		}
	}
	return out
}
