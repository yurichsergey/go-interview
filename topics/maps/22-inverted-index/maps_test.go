package exercise

import (
	"reflect"
	"testing"
)

func TestInvertedIndex(t *testing.T) {
	x := NewIndex()
	x.Add(1, "The quick fox")
	x.Add(2, "the lazy dog")
	x.Add(3, "quick dog")

	tests := []struct {
		name  string
		query string
		want  []int
	}{
		{"one word", "the", []int{1, 2}},
		{"every word must match", "quick dog", []int{3}},
		{"case insensitive", "THE QUICK", []int{1}},
		{"no match", "cat", nil},
		{"one word missing", "quick cat", nil},
		{"empty query", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := x.Search(tt.query)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Search(%q) = %v, want %v", tt.query, got, tt.want)
			}
		})
	}
}
