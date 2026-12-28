package exercise

import (
	"sync"
	"testing"
)

func TestTryWithLockRunsWhenFree(t *testing.T) {
	var mu sync.Mutex
	called := false
	if !TryWithLock(&mu, func() { called = true }) {
		t.Error("TryWithLock on a free mutex = false, want true")
	}
	if !called {
		t.Error("f was not called on a free mutex")
	}
	if !mu.TryLock() {
		t.Error("mutex is still held after TryWithLock returned")
	}
	mu.Unlock()
}

func TestTryWithLockSkipsWhenHeld(t *testing.T) {
	var mu sync.Mutex
	mu.Lock()
	defer mu.Unlock()

	called := false
	if TryWithLock(&mu, func() { called = true }) {
		t.Error("TryWithLock on a held mutex = true, want false")
	}
	if called {
		t.Error("f was called although the mutex was held")
	}
}

func TestTryWithLockReleasesAfterPanic(t *testing.T) {
	var mu sync.Mutex
	func() {
		defer func() { _ = recover() }()
		TryWithLock(&mu, func() { panic("boom") })
	}()
	if !mu.TryLock() {
		t.Error("mutex is still held after f panicked")
	}
	mu.Unlock()
}
