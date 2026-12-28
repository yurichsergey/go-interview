package exercise

import (
	"slices"
	"testing"
)

func TestFilterInts(t *testing.T) {
	even := func(n int) bool { return n%2 == 0 }
	got := Filter([]int{1, 2, 3, 4, 5, 6}, even)
	if !slices.Equal(got, []int{2, 4, 6}) {
		t.Errorf("Filter(evens) = %v, want [2 4 6]", got)
	}
}

func TestFilterStrings(t *testing.T) {
	long := func(s string) bool { return len(s) > 3 }
	got := Filter([]string{"go", "generics", "is", "fun"}, long)
	if !slices.Equal(got, []string{"generics"}) {
		t.Errorf("Filter(long) = %v, want [generics]", got)
	}
}

func TestFilterNoMatch(t *testing.T) {
	got := Filter([]int{1, 3}, func(n int) bool { return n%2 == 0 })
	if len(got) != 0 {
		t.Errorf("Filter with no matches = %v, want empty", got)
	}
}

func TestFilterDoesNotChangeInput(t *testing.T) {
	in := []int{1, 2, 3, 4}
	Filter(in, func(n int) bool { return n > 2 })
	if !slices.Equal(in, []int{1, 2, 3, 4}) {
		t.Errorf("Filter changed its input to %v", in)
	}
}
