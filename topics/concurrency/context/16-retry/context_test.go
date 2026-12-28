package exercise

import (
	"context"
	"errors"
	"testing"
)

func TestRetrySucceedsLater(t *testing.T) {
	calls := 0
	err := Retry(context.Background(), 5, func() error {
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
		t.Errorf("f was called %d times, want 3", calls)
	}
}

func TestRetryReturnsLastError(t *testing.T) {
	errLast := errors.New("attempt 3 failed")
	calls := 0
	err := Retry(context.Background(), 3, func() error {
		calls++
		if calls == 3 {
			return errLast
		}
		return errors.New("earlier failure")
	})
	if !errors.Is(err, errLast) {
		t.Errorf("Retry() = %v, want the last error %v", err, errLast)
	}
	if calls != 3 {
		t.Errorf("f was called %d times, want 3", calls)
	}
}

func TestRetryStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	calls := 0
	err := Retry(ctx, 5, func() error {
		calls++
		cancel() // the work is cancelled during the first attempt
		return errors.New("failed")
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Retry() = %v, want context.Canceled", err)
	}
	if calls != 1 {
		t.Errorf("f was called %d times, want 1", calls)
	}
}

func TestRetryCancelledBeforeStart(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	calls := 0
	err := Retry(ctx, 3, func() error {
		calls++
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Retry() = %v, want context.Canceled", err)
	}
	if calls != 0 {
		t.Errorf("f was called %d times, want 0", calls)
	}
}
