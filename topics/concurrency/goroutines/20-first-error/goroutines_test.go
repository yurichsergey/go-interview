package exercise

import (
	"errors"
	"sync/atomic"
	"testing"
)

func TestFirstError(t *testing.T) {
	t.Run("all succeed", func(t *testing.T) {
		var ran atomic.Int32
		ok := func() error {
			ran.Add(1)
			return nil
		}
		if err := FirstError([]func() error{ok, ok, ok}); err != nil {
			t.Errorf("FirstError() = %v, want nil", err)
		}
		if got := ran.Load(); got != 3 {
			t.Errorf("ran %d tasks, want 3", got)
		}
	})

	t.Run("one fails, all still run", func(t *testing.T) {
		var ran atomic.Int32
		boom := errors.New("boom")
		ok := func() error {
			ran.Add(1)
			return nil
		}
		bad := func() error {
			ran.Add(1)
			return boom
		}

		err := FirstError([]func() error{ok, bad, ok})
		if !errors.Is(err, boom) {
			t.Errorf("FirstError() = %v, want %v", err, boom)
		}
		// FirstError must wait for every task, including those after the failure.
		if got := ran.Load(); got != 3 {
			t.Errorf("ran %d tasks, want 3", got)
		}
	})

	t.Run("no tasks", func(t *testing.T) {
		if err := FirstError(nil); err != nil {
			t.Errorf("FirstError(nil) = %v, want nil", err)
		}
	})
}
