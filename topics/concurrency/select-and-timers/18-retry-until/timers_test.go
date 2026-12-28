package exercise

import (
	"testing"
	"time"
)

func TestRetryUntilSucceeds(t *testing.T) {
	calls := 0
	ok := RetryUntil(time.Second, func() bool {
		calls++
		return calls == 3
	})
	if !ok {
		t.Error("RetryUntil() = false, want true")
	}
	if calls != 3 {
		t.Errorf("attempt was called %d times, want 3", calls)
	}
}

func TestRetryUntilGivesUp(t *testing.T) {
	calls := 0
	ok := RetryUntil(20*time.Millisecond, func() bool {
		calls++
		return false
	})
	if ok {
		t.Error("RetryUntil() = true, want false")
	}
	if calls == 0 {
		t.Error("attempt was never called")
	}
}
