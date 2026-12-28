package exercise

import (
	"errors"
	"testing"
	"time"
)

func TestWithTimeoutFastFunction(t *testing.T) {
	got, err := WithTimeout(func() int { return 7 }, time.Second)
	if err != nil || got != 7 {
		t.Errorf("WithTimeout(fast) = %d, %v; want 7, nil", got, err)
	}
}

func TestWithTimeoutSlowFunction(t *testing.T) {
	got, err := WithTimeout(func() int {
		time.Sleep(500 * time.Millisecond)
		return 1
	}, 10*time.Millisecond)
	if !errors.Is(err, ErrTimeout) || got != 0 {
		t.Errorf("WithTimeout(slow) = %d, %v; want 0, ErrTimeout", got, err)
	}
}
