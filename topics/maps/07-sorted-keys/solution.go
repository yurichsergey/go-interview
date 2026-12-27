//go:build solution

package exercise

import "sort"

// SortedKeys returns the keys of m in ascending order.
// For a nil or empty map it returns an empty, non-nil slice.
func SortedKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
