package exercise

import (
	"slices"
	"testing"
)

func TestDedupSorted(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"nil", nil, nil},
		{"one", []int{5}, []int{5}},
		{"no duplicates", []int{1, 2, 3}, []int{1, 2, 3}},
		{"runs", []int{1, 1, 2, 3, 3, 3, 4}, []int{1, 2, 3, 4}},
		{"all equal", []int{2, 2, 2}, []int{2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DedupSorted(tt.in)
			if !slices.Equal(got, tt.want) {
				t.Errorf("DedupSorted(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestDedupSortedReusesArray(t *testing.T) {
	s := []int{1, 1, 2}
	before := &s[0]

	got := DedupSorted(s)

	if &got[0] != before {
		t.Error("DedupSorted allocated a new array; it must work in place")
	}
}
