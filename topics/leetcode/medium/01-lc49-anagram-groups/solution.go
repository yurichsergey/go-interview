//go:build solution

package exercise

import "sort"

// GroupAnagrams groups words that are anagrams of each other. Each group keeps
// the input order of its words, and the groups appear in the order of their
// first word. For no words it returns an empty, non-nil slice.
func GroupAnagrams(words []string) [][]string {
	groups := [][]string{}
	index := make(map[string]int) // sorted letters -> position in groups
	for _, w := range words {
		letters := []rune(w)
		sort.Slice(letters, func(i, j int) bool { return letters[i] < letters[j] })
		key := string(letters)

		if i, ok := index[key]; ok {
			groups[i] = append(groups[i], w)
			continue
		}
		index[key] = len(groups)
		groups = append(groups, []string{w})
	}
	return groups
}
