package exercise

import (
	"errors"
	"testing"
	"time"
)

func TestRetryBackoffSucceedsLater(t *testing.T) {
	calls := 0
	err := RetryBackoff(5, time.Millisecond, func() error {
		calls++
		if calls < 3 {
			return errors.New("not yet")
		}
		return nil
	})
	if err != nil {
		t.Errorf("RetryBackoff() = %v, want nil", err)
	}
	if calls != 3 {
		t.Errorf("f was called %d times, want 3", calls)
	}
}

func TestRetryBackoffReturnsLastError(t *testing.T) {
	last := errors.New("attempt 3")
	calls := 0
	err := RetryBackoff(3, time.Millisecond, func() error {
		calls++
		if calls == 3 {
			return last
		}
		return errors.New("earlier")
	})
	if !errors.Is(err, last) || calls != 3 {
		t.Errorf("RetryBackoff() = %v after %d calls; want the last error after 3 calls", err, calls)
	}
}

func TestRetryBackoffWaitsGrow(t *testing.T) {
	var times []time.Time
	RetryBackoff(3, 20*time.Millisecond, func() error {
		times = append(times, time.Now())
		return errors.New("always fails")
	})
	if len(times) != 3 {
		t.Fatalf("f was called %d times, want 3", len(times))
	}
	first := times[1].Sub(times[0])
	second := times[2].Sub(times[1])
	if first < 15*time.Millisecond || second < 35*time.Millisecond {
		t.Errorf("waits were %v and %v; want about 20ms and 40ms", first, second)
	}
}

func TestRetryBackoffZeroAttempts(t *testing.T) {
	calls := 0
	err := RetryBackoff(0, time.Millisecond, func() error {
		calls++
		return nil
	})
	if err != nil || calls != 1 {
		t.Errorf("RetryBackoff(0, ok) = %v after %d calls; want nil after 1", err, calls)
	}
}
