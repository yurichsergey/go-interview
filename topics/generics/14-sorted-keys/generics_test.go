package exercise

import (
	"slices"
	"testing"
)

func TestSortedKeysStrings(t *testing.T) {
	m := map[string]int{"b": 2, "a": 1, "c": 3}
	got := SortedKeys(m)
	if !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("SortedKeys() = %v, want [a b c]", got)
	}
}

func TestSortedKeysInts(t *testing.T) {
	m := map[int]bool{10: true, -2: false, 3: true}
	got := SortedKeys(m)
	if !slices.Equal(got, []int{-2, 3, 10}) {
		t.Errorf("SortedKeys() = %v, want [-2 3 10]", got)
	}
}

func TestSortedKeysEmpty(t *testing.T) {
	if got := SortedKeys(map[string]int(nil)); len(got) != 0 {
		t.Errorf("SortedKeys(nil) = %v, want empty", got)
	}
}
