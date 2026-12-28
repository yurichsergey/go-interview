package exercise

import "testing"

func TestCounterSequence(t *testing.T) {
	next := NewCounter(5)
	for _, want := range []int{5, 6, 7} {
		if got := next(); got != want {
			t.Fatalf("next() = %d, want %d", got, want)
		}
	}
}

func TestCountersAreIndependent(t *testing.T) {
	a := NewCounter(0)
	b := NewCounter(100)
	a()
	a()
	if got := b(); got != 100 {
		t.Errorf("b() = %d after a was called twice, want 100", got)
	}
	if got := a(); got != 2 {
		t.Errorf("a() = %d, want 2", got)
	}
}
