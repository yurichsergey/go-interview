package exercise

import "testing"

func TestRepeat(t *testing.T) {
	double := func(x int) int { return x * 2 }
	if got := Repeat(double, 3)(1); got != 8 {
		t.Errorf("Repeat(double, 3)(1) = %d, want 8", got)
	}
}

func TestRepeatZeroIsIdentity(t *testing.T) {
	inc := func(x int) int { return x + 1 }
	if got := Repeat(inc, 0)(5); got != 5 {
		t.Errorf("Repeat(inc, 0)(5) = %d, want 5", got)
	}
	if got := Repeat(inc, -2)(5); got != 5 {
		t.Errorf("Repeat(inc, -2)(5) = %d, want 5", got)
	}
}

func TestRepeatReusesFunction(t *testing.T) {
	calls := 0
	count := func(x int) int {
		calls++
		return x + 1
	}
	add4 := Repeat(count, 4)
	if got := add4(0); got != 4 {
		t.Errorf("add4(0) = %d, want 4", got)
	}
	if got := add4(10); got != 14 {
		t.Errorf("add4(10) = %d, want 14", got)
	}
	if calls != 8 {
		t.Errorf("f was called %d times, want 8", calls)
	}
}
