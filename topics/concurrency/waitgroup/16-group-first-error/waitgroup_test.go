package exercise

import (
	"errors"
	"sync/atomic"
	"testing"
)

func TestGroupZeroValueWithoutTasks(t *testing.T) {
	var g Group
	if err := g.Wait(); err != nil {
		t.Errorf("Wait() = %v, want nil", err)
	}
}

func TestGroupAllSucceed(t *testing.T) {
	var g Group
	var ran atomic.Int32
	for range 4 {
		g.Go(func() error {
			ran.Add(1)
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		t.Errorf("Wait() = %v, want nil", err)
	}
	if got := ran.Load(); got != 4 {
		t.Errorf("%d tasks ran, want 4", got)
	}
}

func TestGroupReturnsErrorAfterAllFinish(t *testing.T) {
	boom := errors.New("boom")
	var g Group
	var ran atomic.Int32

	g.Go(func() error {
		ran.Add(1)
		return boom
	})
	g.Go(func() error {
		ran.Add(1)
		return nil
	})
	g.Go(func() error {
		ran.Add(1)
		return nil
	})

	if err := g.Wait(); !errors.Is(err, boom) {
		t.Errorf("Wait() = %v, want %v", err, boom)
	}
	// Wait must not return until every task has run, not just the failing one.
	if got := ran.Load(); got != 3 {
		t.Errorf("%d tasks ran, want 3", got)
	}
}
