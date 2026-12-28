package exercise

import (
	"slices"
	"testing"
)

func TestFilterInPlaceResult(t *testing.T) {
	even := func(n int) bool { return n%2 == 0 }
	got := FilterInPlace([]int{1, 2, 3, 4, 5, 6}, even)
	if !slices.Equal(got, []int{2, 4, 6}) {
		t.Errorf("FilterInPlace(evens) = %v, want [2 4 6]", got)
	}
}

func TestFilterInPlaceReusesArray(t *testing.T) {
	in := []int{1, 2, 3, 4}
	got := FilterInPlace(in, func(n int) bool { return n%2 == 0 })
	if len(got) != 2 || &got[0] != &in[0] {
		t.Fatalf("result does not start at the input's array: got %v", got)
	}
	if in[0] != 2 || in[1] != 4 {
		t.Errorf("input after FilterInPlace starts with %v, want [2 4 ...]", in[:2])
	}
}

func TestFilterInPlaceNoneKept(t *testing.T) {
	got := FilterInPlace([]int{1, 3}, func(n int) bool { return false })
	if len(got) != 0 {
		t.Errorf("FilterInPlace(none kept) = %v, want empty", got)
	}
}
