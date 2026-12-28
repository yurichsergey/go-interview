package exercise

import (
	"slices"
	"testing"
	"time"
)

func TestRunTicksOrder(t *testing.T) {
	var got []int
	RunTicks(time.Millisecond, 4, func(i int) {
		got = append(got, i)
	})
	if !slices.Equal(got, []int{0, 1, 2, 3}) {
		t.Errorf("RunTicks calls = %v, want [0 1 2 3]", got)
	}
}

func TestRunTicksZero(t *testing.T) {
	called := false
	RunTicks(time.Millisecond, 0, func(int) { called = true })
	if called {
		t.Error("RunTicks with n=0 called f")
	}
}
