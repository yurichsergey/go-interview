//go:build !solution

package exercise

// Index maps each word to the set of document ids that contain it. Words are
// case-insensitive, so "Go" and "go" are the same word. Store the data in a
// field named postings, a map from word to a set of document ids.
type Index struct {
	postings map[string]map[int]struct{}
}

// NewIndex returns an empty index.
func NewIndex() *Index {
	// TODO: implement
	return &Index{}
}

// Add indexes the words in text under docID. Words are separated by spaces.
func (x *Index) Add(docID int, text string) {
	// TODO: implement
}

// Search returns the ids of the documents that contain every word in query, in
// ascending order. Words in query are case-insensitive. If no document matches,
// or query has no words, it returns nil.
func (x *Index) Search(query string) []int {
	// TODO: implement
	return nil
}
