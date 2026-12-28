package exercise

import (
	"slices"
	"testing"
)

func TestConcatValues(t *testing.T) {
	got := Concat([]int{1, 2}, []int{3})
	if !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("Concat() = %v, want [1 2 3]", got)
	}
}

func TestConcatEmpty(t *testing.T) {
	if got := Concat(nil, nil); len(got) != 0 {
		t.Errorf("Concat(nil, nil) = %v, want empty", got)
	}
}

func TestConcatResultIsIndependent(t *testing.T) {
	a := []int{1, 2}
	b := []int{3}
	got := Concat(a, b)
	if len(got) != 3 {
		t.Fatalf("Concat(%v, %v) = %v, want 3 values", a, b, got)
	}
	got[0] = 100
	if a[0] != 1 {
		t.Errorf("changing the result changed a to %v", a)
	}

	a2 := []int{1, 2}
	got2 := Concat(a2, b)
	if len(got2) != 3 {
		t.Fatalf("Concat(%v, %v) = %v, want 3 values", a2, b, got2)
	}
	a2[1] = 200
	if got2[1] != 2 {
		t.Errorf("changing a after Concat changed the result to %v", got2)
	}
}
