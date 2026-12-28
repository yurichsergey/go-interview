package exercise

import (
	"context"
	"errors"
	"reflect"
	"sync/atomic"
	"testing"
)

func TestGatherAllSucceed(t *testing.T) {
	fn := func(v int) func(context.Context) (int, error) {
		return func(context.Context) (int, error) { return v, nil }
	}
	got, err := Gather(context.Background(), fn(0), fn(10), fn(20))
	if err != nil {
		t.Errorf("Gather() error = %v, want nil", err)
	}
	if want := []int{0, 10, 20}; !reflect.DeepEqual(got, want) {
		t.Errorf("Gather() = %v, want %v", got, want)
	}
}

func TestGatherNoFunctions(t *testing.T) {
	got, err := Gather(context.Background())
	if err != nil || len(got) != 0 {
		t.Errorf("Gather() = %v, %v; want an empty slice and nil", got, err)
	}
}

func TestGatherCancelsOthersOnError(t *testing.T) {
	boom := errors.New("boom")
	var sawCancel atomic.Int32

	// Blocks until its context is cancelled, then reports that it stopped.
	blocked := func(ctx context.Context) (int, error) {
		<-ctx.Done()
		sawCancel.Add(1)
		return 0, ctx.Err()
	}
	failing := func(context.Context) (int, error) {
		return 0, boom
	}
	okay := func(context.Context) (int, error) {
		return 5, nil
	}

	got, err := Gather(context.Background(), blocked, failing, okay, blocked)
	if !errors.Is(err, boom) {
		t.Errorf("Gather() error = %v, want %v (the first error in time)", err, boom)
	}
	if want := []int{0, 0, 5, 0}; !reflect.DeepEqual(got, want) {
		t.Errorf("Gather() = %v, want %v", got, want)
	}
	if n := sawCancel.Load(); n != 2 {
		t.Errorf("%d blocked functions saw the cancel, want 2", n)
	}
}
