package exercise

import (
	"strings"
	"testing"
)

func TestSafeCallNoPanic(t *testing.T) {
	ran := false
	err := SafeCall(func() { ran = true })
	if err != nil {
		t.Errorf("SafeCall() = %v, want nil", err)
	}
	if !ran {
		t.Error("f did not run")
	}
}

func TestSafeCallRecoversStringPanic(t *testing.T) {
	err := SafeCall(func() { panic("boom") })
	if err == nil {
		t.Fatal("SafeCall() = nil, want an error after a panic")
	}
	if !strings.Contains(err.Error(), "panic") || !strings.Contains(err.Error(), "boom") {
		t.Errorf("SafeCall() error = %q, want it to mention panic and boom", err)
	}
}

func TestSafeCallRecoversIntPanic(t *testing.T) {
	err := SafeCall(func() { panic(42) })
	if err == nil || !strings.Contains(err.Error(), "42") {
		t.Errorf("SafeCall() = %v, want an error that mentions 42", err)
	}
}
