package exercise

import "testing"

func TestPopEmpty(t *testing.T) {
	var s Stack
	v, ok := s.Pop()
	if ok || v != 0 {
		t.Errorf("Pop() on empty stack = %d, %v; want 0, false", v, ok)
	}
}

func TestLastInFirstOut(t *testing.T) {
	var s Stack
	s.Push(1)
	s.Push(2)
	s.Push(3)
	if got := s.Len(); got != 3 {
		t.Errorf("Len() = %d, want 3", got)
	}
	want := []int{3, 2, 1}
	for _, w := range want {
		v, ok := s.Pop()
		if !ok || v != w {
			t.Fatalf("Pop() = %d, %v; want %d, true", v, ok, w)
		}
	}
	if got := s.Len(); got != 0 {
		t.Errorf("Len() after popping everything = %d, want 0", got)
	}
}

func TestPopThenPush(t *testing.T) {
	var s Stack
	s.Push(10)
	s.Pop()
	s.Push(20)
	s.Push(30)
	if v, _ := s.Pop(); v != 30 {
		t.Errorf("Pop() = %d, want 30", v)
	}
	if v, _ := s.Pop(); v != 20 {
		t.Errorf("Pop() = %d, want 20", v)
	}
}
