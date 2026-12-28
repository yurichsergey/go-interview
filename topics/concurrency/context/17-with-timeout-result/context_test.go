package exercise

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestWithTimeoutResultFinishesInTime(t *testing.T) {
	got, err := WithTimeoutResult(context.Background(), time.Second, func() int { return 7 })
	if err != nil || got != 7 {
		t.Errorf("WithTimeoutResult() = %d, %v; want 7, nil", got, err)
	}
}

func TestWithTimeoutResultTimesOut(t *testing.T) {
	// f waits until release is closed, which happens after the call, so the
	// timeout always wins.
	release := make(chan struct{})
	defer close(release)

	got, err := WithTimeoutResult(context.Background(), 20*time.Millisecond, func() int {
		<-release
		return 99
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error = %v, want context.DeadlineExceeded", err)
	}
	if got != 0 {
		t.Errorf("result = %d, want 0 after a timeout", got)
	}
}

func TestWithTimeoutResultParentCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	release := make(chan struct{})
	defer close(release)

	_, err := WithTimeoutResult(ctx, time.Second, func() int {
		<-release
		return 1
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}
