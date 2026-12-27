//go:build solution

package exercise

import (
	"sort"
	"strings"
)

// Index maps each word to the set of document ids that contain it. Words are
// case-insensitive, so "Go" and "go" are the same word. Store the data in a
// field named postings, a map from word to a set of document ids.
type Index struct {
	postings map[string]map[int]struct{}
}

// NewIndex returns an empty index.
func NewIndex() *Index {
	return &Index{postings: make(map[string]map[int]struct{})}
}

// Add indexes the words in text under docID. Words are separated by spaces.
func (x *Index) Add(docID int, text string) {
	for _, w := range strings.Fields(strings.ToLower(text)) {
		ids, ok := x.postings[w]
		if !ok {
			ids = make(map[int]struct{})
			x.postings[w] = ids
		}
		ids[docID] = struct{}{}
	}
}

// Search returns the ids of the documents that contain every word in query, in
// ascending order. Words in query are case-insensitive. If no document matches,
// or query has no words, it returns nil.
func (x *Index) Search(query string) []int {
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		return nil
	}

	var result []int
	for id := range x.postings[words[0]] {
		all := true
		for _, w := range words[1:] {
			if _, ok := x.postings[w][id]; !ok {
				all = false
				break
			}
		}
		if all {
			result = append(result, id)
		}
	}
	sort.Ints(result)
	return result
}
