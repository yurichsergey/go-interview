package exercise

import (
	"slices"
	"testing"
)

// assertInts is a helper. t.Helper makes a failure point at the line in the test
// that called it, not at the line inside this function.
func assertInts(t *testing.T, got, want []int) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestReverse(t *testing.T) {
	assertInts(t, Reverse([]int{1, 2, 3}), []int{3, 2, 1})
	assertInts(t, Reverse([]int{7}), []int{7})
	assertInts(t, Reverse(nil), nil)
}

func TestReverseDoesNotChangeInput(t *testing.T) {
	in := []int{1, 2, 3}
	Reverse(in)
	assertInts(t, in, []int{1, 2, 3})
}
