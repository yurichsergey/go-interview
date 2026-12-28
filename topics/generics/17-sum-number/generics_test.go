package exercise

import "testing"

type Celsius float64

func TestSumInts(t *testing.T) {
	if got := Sum([]int{1, 2, 3, 4}); got != 10 {
		t.Errorf("Sum(ints) = %d, want 10", got)
	}
}

func TestSumFloats(t *testing.T) {
	if got := Sum([]float64{0.5, 0.25}); got != 0.75 {
		t.Errorf("Sum(floats) = %v, want 0.75", got)
	}
}

func TestSumNamedType(t *testing.T) {
	got := Sum([]Celsius{1.5, 2})
	if got != 3.5 {
		t.Errorf("Sum(Celsius) = %v, want 3.5", got)
	}
}

func TestSumEmpty(t *testing.T) {
	if got := Sum([]int(nil)); got != 0 {
		t.Errorf("Sum(nil) = %d, want 0", got)
	}
}
