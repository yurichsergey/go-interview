package exercise

import (
	"slices"
	"testing"
)

func TestRunIndexed(t *testing.T) {
	got := RunIndexed([]int{3, 1, 4, 1, 5})
	want := []int{30, 10, 40, 10, 50}
	if !slices.Equal(got, want) {
		t.Errorf("RunIndexed() = %v, want %v", got, want)
	}
}

func TestRunIndexedEmpty(t *testing.T) {
	if got := RunIndexed(nil); len(got) != 0 {
		t.Errorf("RunIndexed(nil) = %v, want empty", got)
	}
}
