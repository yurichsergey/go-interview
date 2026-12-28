package exercise

import (
	"slices"
	"testing"
)

func TestRoundRobinInterleavesSteps(t *testing.T) {
	tasks := []func(yield func(string)){
		func(yield func(string)) {
			yield("a1")
			yield("a2")
			yield("a3")
		},
		func(yield func(string)) {
			yield("b1")
			yield("b2")
		},
	}
	got := RoundRobin(tasks)
	want := []string{"a1", "b1", "a2", "b2", "a3"}
	if !slices.Equal(got, want) {
		t.Errorf("RoundRobin() = %v, want %v", got, want)
	}
}

func TestRoundRobinTaskWithoutSteps(t *testing.T) {
	tasks := []func(yield func(string)){
		func(yield func(string)) {},
		func(yield func(string)) { yield("only") },
	}
	got := RoundRobin(tasks)
	if want := []string{"only"}; !slices.Equal(got, want) {
		t.Errorf("RoundRobin() = %v, want %v", got, want)
	}
}

func TestRoundRobinNoTasks(t *testing.T) {
	if got := RoundRobin(nil); len(got) != 0 {
		t.Errorf("RoundRobin(nil) = %v, want no labels", got)
	}
}
