package exercise

import (
	"context"
	"testing"
	"time"
)

func TestIsDone(t *testing.T) {
	t.Run("running", func(t *testing.T) {
		if IsDone(context.Background()) {
			t.Error("IsDone(Background) = true, want false")
		}
	})

	t.Run("cancelled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if !IsDone(ctx) {
			t.Error("IsDone(cancelled) = false, want true")
		}
	})

	t.Run("deadline passed", func(t *testing.T) {
		ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
		defer cancel()
		if !IsDone(ctx) {
			t.Error("IsDone(expired deadline) = false, want true")
		}
	})
}
