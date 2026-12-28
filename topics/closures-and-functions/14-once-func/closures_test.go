package exercise

import "testing"

func TestOnceCallsOnce(t *testing.T) {
	calls := 0
	run := Once(func() { calls++ })
	for range 5 {
		run()
	}
	if calls != 1 {
		t.Errorf("f ran %d times, want 1", calls)
	}
}

func TestOnceRunsFirstCall(t *testing.T) {
	var got []string
	run := Once(func() { got = append(got, "ran") })
	run()
	if len(got) != 1 || got[0] != "ran" {
		t.Errorf("after the first call, got = %v, want [ran]", got)
	}
}

func TestOnceSeparateFunctions(t *testing.T) {
	calls := 0
	f := func() { calls++ }
	a := Once(f)
	b := Once(f)
	a()
	b()
	if calls != 2 {
		t.Errorf("f ran %d times for two Once wrappers, want 2", calls)
	}
}
