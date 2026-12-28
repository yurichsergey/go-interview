package exercise

import "testing"

func TestMemoizeResults(t *testing.T) {
	square := Memoize(func(n int) int { return n * n })
	if got := square(7); got != 49 {
		t.Errorf("square(7) = %d, want 49", got)
	}
	if got := square(7); got != 49 {
		t.Errorf("second square(7) = %d, want 49", got)
	}
}

func TestMemoizeCallsEachArgumentOnce(t *testing.T) {
	calls := 0
	slow := Memoize(func(n int) int {
		calls++
		return n + 1
	})
	for _, n := range []int{1, 2, 1, 1, 2, 3} {
		slow(n)
	}
	if calls != 3 {
		t.Errorf("f was called %d times for 3 distinct arguments, want 3", calls)
	}
}

func TestMemoizeZeroResult(t *testing.T) {
	calls := 0
	zero := Memoize(func(n int) int {
		calls++
		return 0
	})
	zero(4)
	zero(4)
	if calls != 1 {
		t.Errorf("f returning 0 was called %d times, want 1", calls)
	}
}
