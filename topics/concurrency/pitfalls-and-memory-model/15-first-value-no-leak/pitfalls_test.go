package exercise

import (
	"testing"
	"time"
)

func TestFirstValueIsOneOfTheResults(t *testing.T) {
	got := FirstValue(
		func() int { return 1 },
		func() int { return 2 },
		func() int { return 3 },
	)
	if got != 1 && got != 2 && got != 3 {
		t.Errorf("FirstValue() = %d, want one of 1, 2, 3", got)
	}
}

func TestFirstValuePicksFastest(t *testing.T) {
	got := FirstValue(
		func() int {
			time.Sleep(time.Second)
			return 1
		},
		func() int { return 2 },
	)
	if got != 2 {
		t.Errorf("FirstValue() = %d, want 2 (the fast one)", got)
	}
}

func TestFirstValueNoFunctions(t *testing.T) {
	if got := FirstValue(); got != 0 {
		t.Errorf("FirstValue() with no functions = %d, want 0", got)
	}
}
