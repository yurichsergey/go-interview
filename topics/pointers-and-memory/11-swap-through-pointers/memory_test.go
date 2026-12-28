package exercise

import "testing"

func TestSwap(t *testing.T) {
	x, y := 1, 2
	Swap(&x, &y)
	if x != 2 || y != 1 {
		t.Errorf("after Swap: x = %d, y = %d; want 2, 1", x, y)
	}
}

func TestSwapSamePointer(t *testing.T) {
	x := 7
	Swap(&x, &x)
	if x != 7 {
		t.Errorf("Swap(&x, &x) changed x to %d, want 7", x)
	}
}

func TestSwapKeepsPointers(t *testing.T) {
	x, y := 1, 2
	px, py := &x, &y
	Swap(px, py)
	if px != &x || py != &y {
		t.Error("Swap changed which variables the pointers refer to")
	}
}
