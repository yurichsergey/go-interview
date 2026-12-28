package exercise

import "testing"

func TestCurry3(t *testing.T) {
	sum3 := func(a, b, c int) int { return a + b + c }
	if got := Curry3(sum3)(1)(2)(3); got != 6 {
		t.Errorf("Curry3(sum3)(1)(2)(3) = %d, want 6", got)
	}
}

func TestCurry3Order(t *testing.T) {
	// The arguments must reach f in the same order they are given.
	weird := func(a, b, c int) int { return a*100 + b*10 + c }
	if got := Curry3(weird)(4)(5)(6); got != 456 {
		t.Errorf("Curry3(weird)(4)(5)(6) = %d, want 456", got)
	}
}

func TestCurry3Partial(t *testing.T) {
	mul3 := func(a, b, c int) int { return a * b * c }
	times2 := Curry3(mul3)(2)
	times2x3 := times2(3)
	if got := times2x3(5); got != 30 {
		t.Errorf("partial application gave %d, want 30", got)
	}
	if got := times2x3(1); got != 6 {
		t.Errorf("reusing the partial function gave %d, want 6", got)
	}
}
