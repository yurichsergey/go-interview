package exercise

import "testing"

func TestComposeOrder(t *testing.T) {
	addOne := func(x int) int { return x + 1 }
	double := func(x int) int { return x * 2 }

	// (3 + 1) * 2 = 8 when applied left to right.
	if got := Compose(addOne, double)(3); got != 8 {
		t.Errorf("Compose(addOne, double)(3) = %d, want 8", got)
	}
	// (3 * 2) + 1 = 7 when applied left to right.
	if got := Compose(double, addOne)(3); got != 7 {
		t.Errorf("Compose(double, addOne)(3) = %d, want 7", got)
	}
}

func TestComposeNoFunctions(t *testing.T) {
	if got := Compose()(42); got != 42 {
		t.Errorf("Compose()(42) = %d, want 42", got)
	}
}

func TestComposeSingle(t *testing.T) {
	neg := func(x int) int { return -x }
	if got := Compose(neg)(5); got != -5 {
		t.Errorf("Compose(neg)(5) = %d, want -5", got)
	}
}
