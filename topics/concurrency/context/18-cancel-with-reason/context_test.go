package exercise

import (
	"context"
	"errors"
	"testing"
)

func TestWithCancelReason(t *testing.T) {
	ctx, cancel := WithCancelReason(context.Background())
	if ctx.Err() != nil {
		t.Fatalf("new context already has error %v", ctx.Err())
	}

	cancel("disk full")

	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Errorf("Err() = %v, want context.Canceled", ctx.Err())
	}
	if cause := context.Cause(ctx); cause == nil || cause.Error() != "disk full" {
		t.Errorf("Cause() = %v, want \"disk full\"", cause)
	}
}

func TestWithCancelReasonFirstCallWins(t *testing.T) {
	ctx, cancel := WithCancelReason(context.Background())
	cancel("first")
	cancel("second")

	if cause := context.Cause(ctx); cause == nil || cause.Error() != "first" {
		t.Errorf("Cause() = %v, want \"first\"", cause)
	}
}

func TestWithCancelReasonFollowsParent(t *testing.T) {
	parent, cancelParent := context.WithCancel(context.Background())
	ctx, cancel := WithCancelReason(parent)
	defer cancel("unused")

	cancelParent()
	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Errorf("child Err() = %v after the parent was cancelled, want context.Canceled", ctx.Err())
	}
}
