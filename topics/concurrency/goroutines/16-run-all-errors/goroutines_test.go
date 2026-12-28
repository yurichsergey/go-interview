package exercise

import (
	"errors"
	"sync/atomic"
	"testing"
)

func TestRunAll(t *testing.T) {
	errA := errors.New("task a failed")
	errC := errors.New("task c failed")

	var ran atomic.Int32
	task := func(err error) func() error {
		return func() error {
			ran.Add(1)
			return err
		}
	}

	tasks := []func() error{task(nil), task(errA), task(nil), task(errC)}
	errs := RunAll(tasks)

	if len(errs) != len(tasks) {
		t.Fatalf("RunAll returned %d errors, want %d", len(errs), len(tasks))
	}
	want := []error{nil, errA, nil, errC}
	for i := range want {
		if errs[i] != want[i] {
			t.Errorf("errs[%d] = %v, want %v", i, errs[i], want[i])
		}
	}
	if got := ran.Load(); got != int32(len(tasks)) {
		t.Errorf("ran %d tasks, want %d (RunAll must not stop early)", got, len(tasks))
	}

	if got := RunAll(nil); len(got) != 0 {
		t.Errorf("RunAll(nil) returned %d errors, want 0", len(got))
	}
}
