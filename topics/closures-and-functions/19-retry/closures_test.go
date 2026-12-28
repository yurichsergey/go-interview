package exercise

import (
	"errors"
	"testing"
)

func TestRetrySucceedsLater(t *testing.T) {
	calls := 0
	err := Retry(5, func() error {
		calls++
		if calls < 3 {
			return errors.New("not yet")
		}
		return nil
	})
	if err != nil {
		t.Errorf("Retry() = %v, want nil", err)
	}
	if calls != 3 {
		t.Errorf("f was called %d times, want 3 (it stops at the first success)", calls)
	}
}

func TestRetryReturnsLastError(t *testing.T) {
	calls := 0
	last := errors.New("attempt 3")
	err := Retry(3, func() error {
		calls++
		if calls == 3 {
			return last
		}
		return errors.New("earlier")
	})
	if !errors.Is(err, last) {
		t.Errorf("Retry() = %v, want the last error %v", err, last)
	}
	if calls != 3 {
		t.Errorf("f was called %d times, want 3", calls)
	}
}

func TestRetryAtLeastOnce(t *testing.T) {
	calls := 0
	err := Retry(0, func() error {
		calls++
		return nil
	})
	if err != nil || calls != 1 {
		t.Errorf("Retry(0, ok) = %v after %d calls; want nil after 1 call", err, calls)
	}
}
