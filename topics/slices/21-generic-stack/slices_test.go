package exercise

import "testing"

func TestStackPushPop(t *testing.T) {
	var s Stack[int]

	if s.Len() != 0 {
		t.Fatalf("new stack Len = %d, want 0", s.Len())
	}

	s.Push(1)
	s.Push(2)
	s.Push(3)
	if s.Len() != 3 {
		t.Fatalf("Len after 3 pushes = %d, want 3", s.Len())
	}

	for _, want := range []int{3, 2, 1} {
		got, ok := s.Pop()
		if !ok || got != want {
			t.Fatalf("Pop = (%d, %v), want (%d, true)", got, ok, want)
		}
	}
}

func TestStackPopEmpty(t *testing.T) {
	var s Stack[string]

	got, ok := s.Pop()
	if ok || got != "" {
		t.Errorf("Pop on empty stack = (%q, %v), want (\"\", false)", got, ok)
	}
}

func TestStackPopClearsSlot(t *testing.T) {
	var s Stack[*int]
	s.Push(new(int))
	s.Push(new(int))

	s.Pop()

	// After one Pop the stack has length 1, but the array still has room for
	// two elements. The popped slot must be cleared so it does not keep the
	// value alive.
	if s.items[:2][1] != nil {
		t.Error("Pop did not clear the vacated slot")
	}
}
