package exercise

import (
	"slices"
	"testing"
)

func isEven(n int) bool { return n%2 == 0 }

func TestFilterInPlace(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"nil", nil, nil},
		{"keep some", []int{1, 2, 3, 4, 5, 6}, []int{2, 4, 6}},
		{"keep none", []int{1, 3, 5}, []int{}},
		{"keep all", []int{2, 4}, []int{2, 4}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FilterInPlace(tt.in, isEven)
			if !slices.Equal(got, tt.want) {
				t.Errorf("FilterInPlace(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestFilterInPlaceReusesArray(t *testing.T) {
	s := []int{1, 2, 3, 4}
	before := &s[0]

	got := FilterInPlace(s, isEven)

	if &got[0] != before {
		t.Error("FilterInPlace allocated a new array; it must reuse the input")
	}
}
