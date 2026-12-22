package exercise

import (
	"slices"
	"strings"
	"testing"
)

func TestMap(t *testing.T) {
	got := Map([]int{1, 2, 3}, func(n int) string { return strings.Repeat("*", n) })
	want := []string{"*", "**", "***"}
	if !slices.Equal(got, want) {
		t.Errorf("Map = %v, want %v", got, want)
	}

	if got := Map([]int{}, func(n int) int { return n }); len(got) != 0 {
		t.Errorf("Map on empty slice = %v, want empty", got)
	}
}

func TestFilter(t *testing.T) {
	in := []int{1, 2, 3, 4, 5, 6}
	got := Filter(in, func(n int) bool { return n%2 == 0 })
	want := []int{2, 4, 6}
	if !slices.Equal(got, want) {
		t.Errorf("Filter = %v, want %v", got, want)
	}

	if !slices.Equal(in, []int{1, 2, 3, 4, 5, 6}) {
		t.Errorf("Filter modified its input: %v", in)
	}
}

func TestReduce(t *testing.T) {
	sum := Reduce([]int{1, 2, 3, 4}, 0, func(acc, n int) int { return acc + n })
	if sum != 10 {
		t.Errorf("Reduce sum = %d, want 10", sum)
	}

	joined := Reduce([]string{"a", "b", "c"}, "", func(acc, s string) string { return acc + s })
	if joined != "abc" {
		t.Errorf("Reduce concat = %q, want %q", joined, "abc")
	}

	empty := Reduce([]int{}, 42, func(acc, n int) int { return acc + n })
	if empty != 42 {
		t.Errorf("Reduce on empty slice = %d, want init 42", empty)
	}
}
