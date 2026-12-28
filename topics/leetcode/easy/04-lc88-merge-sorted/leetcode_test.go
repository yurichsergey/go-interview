package exercise

import (
	"slices"
	"testing"
)

func TestMergeSorted(t *testing.T) {
	tests := []struct {
		name string
		a, b []int
		want []int
	}{
		{"both empty", nil, nil, nil},
		{"first empty", nil, []int{1, 2}, []int{1, 2}},
		{"second empty", []int{1, 2}, nil, []int{1, 2}},
		{"interleaved", []int{1, 4, 6}, []int{2, 3, 7}, []int{1, 2, 3, 4, 6, 7}},
		{"all of a first", []int{1, 2}, []int{5, 6}, []int{1, 2, 5, 6}},
		{"duplicates", []int{1, 3, 3}, []int{3, 4}, []int{1, 3, 3, 3, 4}},
		{"negatives", []int{-5, 0}, []int{-7, 2}, []int{-7, -5, 0, 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MergeSorted(tt.a, tt.b)
			if !slices.Equal(got, tt.want) {
				t.Errorf("MergeSorted(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestMergeSortedDoesNotModifyInputs(t *testing.T) {
	a := []int{1, 3}
	b := []int{2, 4}

	MergeSorted(a, b)

	if !slices.Equal(a, []int{1, 3}) || !slices.Equal(b, []int{2, 4}) {
		t.Errorf("inputs were modified: a=%v b=%v", a, b)
	}
}
