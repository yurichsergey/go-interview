package exercise

import (
	"slices"
	"testing"
)

func TestMap(t *testing.T) {
	got := Map([]int{1, 2, 3}, func(x int) int { return x * x })
	if !slices.Equal(got, []int{1, 4, 9}) {
		t.Errorf("Map(squares) = %v, want [1 4 9]", got)
	}
}

func TestMapEmpty(t *testing.T) {
	if got := Map(nil, func(x int) int { return x }); len(got) != 0 {
		t.Errorf("Map(nil) = %v, want empty", got)
	}
}

func TestFilter(t *testing.T) {
	got := Filter([]int{1, 2, 3, 4, 5}, func(x int) bool { return x > 2 })
	if !slices.Equal(got, []int{3, 4, 5}) {
		t.Errorf("Filter(>2) = %v, want [3 4 5]", got)
	}
}

func TestFilterNoMatch(t *testing.T) {
	if got := Filter([]int{1, 2}, func(int) bool { return false }); len(got) != 0 {
		t.Errorf("Filter(none) = %v, want empty", got)
	}
}

func TestMapAndFilterDoNotChangeInput(t *testing.T) {
	in := []int{1, 2, 3}
	Map(in, func(x int) int { return -x })
	Filter(in, func(x int) bool { return x > 1 })
	if !slices.Equal(in, []int{1, 2, 3}) {
		t.Errorf("input changed to %v", in)
	}
}
