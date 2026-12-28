package exercise

import (
	"slices"
	"testing"
)

func TestListPushFrontOrder(t *testing.T) {
	var l List[int]
	l.PushFront(1)
	l.PushFront(2)
	l.PushFront(3)
	if got := l.ToSlice(); !slices.Equal(got, []int{3, 2, 1}) {
		t.Errorf("ToSlice() = %v, want [3 2 1]", got)
	}
}

func TestListLen(t *testing.T) {
	var l List[string]
	if l.Len() != 0 {
		t.Errorf("Len() of empty list = %d, want 0", l.Len())
	}
	l.PushFront("a")
	l.PushFront("b")
	if got := l.Len(); got != 2 {
		t.Errorf("Len() = %d, want 2", got)
	}
}

func TestListEmptyToSlice(t *testing.T) {
	var l List[float64]
	if got := l.ToSlice(); len(got) != 0 {
		t.Errorf("ToSlice() of empty list = %v, want empty", got)
	}
}
