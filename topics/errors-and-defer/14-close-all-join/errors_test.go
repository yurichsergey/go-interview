package exercise

import (
	"errors"
	"testing"
)

// fakeCloser records that it was closed and returns err from Close.
type fakeCloser struct {
	err    error
	closed bool
}

func (f *fakeCloser) Close() error {
	f.closed = true
	return f.err
}

func TestCloseAllNoErrors(t *testing.T) {
	a, b := &fakeCloser{}, &fakeCloser{}
	if err := CloseAll(a, b); err != nil {
		t.Errorf("CloseAll() = %v, want nil", err)
	}
	if !a.closed || !b.closed {
		t.Errorf("closed = %v, %v; want both true", a.closed, b.closed)
	}
}

func TestCloseAllKeepsGoingAfterError(t *testing.T) {
	errA := errors.New("a failed")
	errC := errors.New("c failed")
	a := &fakeCloser{err: errA}
	b := &fakeCloser{}
	c := &fakeCloser{err: errC}

	err := CloseAll(a, b, c)
	if !a.closed || !b.closed || !c.closed {
		t.Errorf("closed = %v, %v, %v; want all true", a.closed, b.closed, c.closed)
	}
	if !errors.Is(err, errA) || !errors.Is(err, errC) {
		t.Errorf("CloseAll() = %v; want both errA and errC", err)
	}
}

func TestCloseAllNoClosers(t *testing.T) {
	if err := CloseAll(); err != nil {
		t.Errorf("CloseAll() with no closers = %v, want nil", err)
	}
}
