package exercise

import "testing"

func TestMulIdentity(t *testing.T) {
	identity := Matrix{{1, 0}, {0, 1}}
	a := Matrix{{1, 2}, {3, 4}}
	if got := a.Mul(identity); got != a {
		t.Errorf("a * I = %v, want %v", got, a)
	}
	if got := identity.Mul(a); got != a {
		t.Errorf("I * a = %v, want %v", got, a)
	}
}

func TestMulExample(t *testing.T) {
	a := Matrix{{1, 2}, {3, 4}}
	b := Matrix{{5, 6}, {7, 8}}
	want := Matrix{{19, 22}, {43, 50}}
	if got := a.Mul(b); got != want {
		t.Errorf("a * b = %v, want %v", got, want)
	}
}

func TestMulDoesNotChangeInputs(t *testing.T) {
	a := Matrix{{1, 2}, {3, 4}}
	b := Matrix{{5, 6}, {7, 8}}
	a.Mul(b)
	if a != (Matrix{{1, 2}, {3, 4}}) || b != (Matrix{{5, 6}, {7, 8}}) {
		t.Errorf("Mul changed its inputs: a = %v, b = %v", a, b)
	}
}

func TestFib(t *testing.T) {
	want := []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34, 55}
	for n, w := range want {
		if got := Fib(n); got != w {
			t.Errorf("Fib(%d) = %d, want %d", n, got, w)
		}
	}
	if got := Fib(20); got != 6765 {
		t.Errorf("Fib(20) = %d, want 6765", got)
	}
	if got := Fib(-1); got != 0 {
		t.Errorf("Fib(-1) = %d, want 0", got)
	}
}
