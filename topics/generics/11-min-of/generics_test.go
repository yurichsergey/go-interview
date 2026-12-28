package exercise

import "testing"

func TestMinOfInts(t *testing.T) {
	got, ok := MinOf([]int{3, 1, 2})
	if !ok || got != 1 {
		t.Errorf("MinOf([3 1 2]) = %d, %v; want 1, true", got, ok)
	}
}

func TestMinOfStrings(t *testing.T) {
	got, ok := MinOf([]string{"pear", "apple", "fig"})
	if !ok || got != "apple" {
		t.Errorf("MinOf(strings) = %q, %v; want \"apple\", true", got, ok)
	}
}

func TestMinOfFloats(t *testing.T) {
	got, ok := MinOf([]float64{2.5, -1, 0})
	if !ok || got != -1 {
		t.Errorf("MinOf(floats) = %v, %v; want -1, true", got, ok)
	}
}

func TestMinOfEmpty(t *testing.T) {
	got, ok := MinOf([]int(nil))
	if ok || got != 0 {
		t.Errorf("MinOf(nil) = %d, %v; want 0, false", got, ok)
	}
}
