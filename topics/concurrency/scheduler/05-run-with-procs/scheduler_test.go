package exercise

import (
	"runtime"
	"testing"
)

func TestRunWithProcsSetsAndRestores(t *testing.T) {
	before := runtime.GOMAXPROCS(0)
	called := false
	RunWithProcs(1, func() {
		called = true
		if got := runtime.GOMAXPROCS(0); got != 1 {
			t.Errorf("inside f, GOMAXPROCS = %d, want 1", got)
		}
	})
	if !called {
		t.Fatal("f was not called")
	}
	if got := runtime.GOMAXPROCS(0); got != before {
		t.Errorf("after RunWithProcs, GOMAXPROCS = %d, want %d", got, before)
	}
}

func TestRunWithProcsRestoresAfterPanic(t *testing.T) {
	before := runtime.GOMAXPROCS(0)
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		RunWithProcs(3, func() {
			if got := runtime.GOMAXPROCS(0); got != 3 {
				t.Errorf("inside f, GOMAXPROCS = %d, want 3", got)
			}
			panic("boom")
		})
	}()
	if recovered != "boom" {
		t.Errorf("recovered %v, want the panic value boom", recovered)
	}
	if got := runtime.GOMAXPROCS(0); got != before {
		t.Errorf("after the panic, GOMAXPROCS = %d, want %d", got, before)
	}
}
