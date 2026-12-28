//go:build !solution

package exercise

import "cmp"

// SortedKeys returns the keys of m in ascending order. For a nil or empty map it
// returns an empty slice.
func SortedKeys[K cmp.Ordered, V any](m map[K]V) []K {
	// TODO: implement
	return nil
}
