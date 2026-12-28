package exercise

import "testing"

func TestFirstNonNilSkipsNil(t *testing.T) {
	b := 2
	if got := FirstNonNil(nil, &b, nil); got != &b {
		t.Errorf("FirstNonNil(nil, &b, nil) = %v, want &b", got)
	}
}

func TestFirstNonNilPicksEarliest(t *testing.T) {
	a, b := 1, 2
	if got := FirstNonNil(&a, &b); got != &a {
		t.Errorf("FirstNonNil(&a, &b) returned the later pointer")
	}
}

func TestFirstNonNilAllNil(t *testing.T) {
	if got := FirstNonNil(nil, nil); got != nil {
		t.Errorf("FirstNonNil(nil, nil) = %v, want nil", got)
	}
	if got := FirstNonNil(); got != nil {
		t.Errorf("FirstNonNil() with no arguments = %v, want nil", got)
	}
}
