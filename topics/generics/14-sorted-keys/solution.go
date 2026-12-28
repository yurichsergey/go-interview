//go:build solution

package exercise

import (
	"cmp"
	"slices"
)

// SortedKeys returns the keys of m in ascending order. For a nil or empty map it
// returns an empty slice.
func SortedKeys[K cmp.Ordered, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
