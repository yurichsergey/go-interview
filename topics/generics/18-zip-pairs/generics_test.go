package exercise

import (
	"slices"
	"testing"
)

func TestZipStopsAtShorter(t *testing.T) {
	got := Zip([]int{1, 2, 3}, []string{"a", "b"})
	want := []Pair[int, string]{{1, "a"}, {2, "b"}}
	if !slices.Equal(got, want) {
		t.Errorf("Zip() = %v, want %v", got, want)
	}
}

func TestZipShorterFirst(t *testing.T) {
	got := Zip([]bool{true}, []float64{0.5, 1.5, 2.5})
	want := []Pair[bool, float64]{{true, 0.5}}
	if !slices.Equal(got, want) {
		t.Errorf("Zip() = %v, want %v", got, want)
	}
}

func TestZipEmpty(t *testing.T) {
	if got := Zip([]int{}, []int{1, 2}); len(got) != 0 {
		t.Errorf("Zip(empty, ...) = %v, want no pairs", got)
	}
}
