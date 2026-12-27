//go:build solution

package exercise

// GroupBy puts each word into the group named by key(word). Words in the same
// group keep their input order. For a nil or empty slice it returns an empty,
// non-nil map.
func GroupBy(words []string, key func(string) int) map[int][]string {
	groups := make(map[int][]string)
	for _, w := range words {
		k := key(w)
		groups[k] = append(groups[k], w)
	}
	return groups
}
