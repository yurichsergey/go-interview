package exercise

import "testing"

func TestLastPtrWritesThrough(t *testing.T) {
	s := []int{1, 2, 3}
	p := LastPtr(s)
	if p == nil {
		t.Fatal("LastPtr([1 2 3]) = nil, want a pointer")
	}
	if *p != 3 {
		t.Errorf("*LastPtr() = %d, want 3", *p)
	}
	*p = 30
	if s[2] != 30 {
		t.Errorf("writing through the pointer left s = %v, want the last element changed to 30", s)
	}
}

func TestLastPtrSingle(t *testing.T) {
	s := []int{9}
	if p := LastPtr(s); p == nil || *p != 9 {
		t.Errorf("LastPtr([9]) = %v, want a pointer to 9", p)
	}
}

func TestLastPtrEmpty(t *testing.T) {
	if got := LastPtr(nil); got != nil {
		t.Errorf("LastPtr(nil) = %v, want nil", got)
	}
}
