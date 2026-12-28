package exercise

import "testing"

func TestMemoizeCallsEachKeyOnce(t *testing.T) {
	calls := 0
	square := Memoize(func(n int) int {
		calls++
		return n * n
	})
	for range 3 {
		if got := square(4); got != 16 {
			t.Fatalf("square(4) = %d, want 16", got)
		}
	}
	if got := square(5); got != 25 {
		t.Errorf("square(5) = %d, want 25", got)
	}
	if calls != 2 {
		t.Errorf("f was called %d times for two distinct keys, want 2", calls)
	}
}

func TestMemoizeStrings(t *testing.T) {
	calls := 0
	upper := Memoize(func(s string) string {
		calls++
		return s + "!"
	})
	upper("go")
	upper("go")
	if got := upper("go"); got != "go!" {
		t.Errorf("upper(go) = %q, want \"go!\"", got)
	}
	if calls != 1 {
		t.Errorf("f was called %d times, want 1", calls)
	}
}
