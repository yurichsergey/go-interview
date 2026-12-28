package exercise

import (
	"errors"
	"sync/atomic"
	"testing"
)

func TestFirstErrorAllOK(t *testing.T) {
	tasks := []func() error{
		func() error { return nil },
		func() error { return nil },
	}
	if err := FirstError(tasks); err != nil {
		t.Errorf("FirstError(all ok) = %v, want nil", err)
	}
}

func TestFirstErrorOneFails(t *testing.T) {
	boom := errors.New("boom")
	var ran atomic.Int32
	tasks := []func() error{
		func() error { ran.Add(1); return nil },
		func() error { ran.Add(1); return boom },
		func() error { ran.Add(1); return nil },
	}
	if err := FirstError(tasks); !errors.Is(err, boom) {
		t.Errorf("FirstError() = %v, want boom", err)
	}
	if ran.Load() != 3 {
		t.Errorf("%d tasks ran, want all 3 to finish", ran.Load())
	}
}

func TestFirstErrorNoTasks(t *testing.T) {
	if err := FirstError(nil); err != nil {
		t.Errorf("FirstError(nil) = %v, want nil", err)
	}
}
