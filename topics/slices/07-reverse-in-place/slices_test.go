package exercise

import (
	"slices"
	"testing"
)

func TestReverse(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"nil", nil, nil},
		{"one", []int{7}, []int{7}},
		{"even", []int{1, 2, 3, 4}, []int{4, 3, 2, 1}},
		{"odd", []int{1, 2, 3, 4, 5}, []int{5, 4, 3, 2, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			Reverse(tt.in)
			if !slices.Equal(tt.in, tt.want) {
				t.Errorf("after Reverse: got %v, want %v", tt.in, tt.want)
			}
		})
	}
}

func TestReverseIsInPlace(t *testing.T) {
	s := []int{1, 2, 3}
	before := &s[0]

	Reverse(s)

	if &s[0] != before {
		t.Error("Reverse returned a different backing array; it must work in place")
	}
}
