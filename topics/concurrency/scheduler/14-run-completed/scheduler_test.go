package exercise

import (
	"runtime"
	"testing"
)

func TestRunCompletedReturnsTrueAfterNormalReturn(t *testing.T) {
	if !RunCompleted(func() {}) {
		t.Error("RunCompleted(f) = false when f returned normally, want true")
	}
}

func TestRunCompletedReturnsFalseAfterGoexit(t *testing.T) {
	if RunCompleted(func() { runtime.Goexit() }) {
		t.Error("RunCompleted(f) = true when f called runtime.Goexit, want false")
	}
}

func TestRunCompletedRunsDeferredCallsAfterGoexit(t *testing.T) {
	ran := false
	RunCompleted(func() {
		defer func() { ran = true }()
		runtime.Goexit()
	})
	if !ran {
		t.Error("deferred call did not run after runtime.Goexit")
	}
}
