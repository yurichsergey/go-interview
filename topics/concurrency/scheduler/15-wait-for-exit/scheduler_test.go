package exercise

import (
	"runtime"
	"testing"
	"time"
)

func TestWaitForExitAfterGoroutinesFinish(t *testing.T) {
	before := runtime.NumGoroutine()
	for range 3 {
		go func() {}()
	}
	if !WaitForExit(before, time.Second) {
		t.Errorf("WaitForExit(%d) = false after the goroutines finished", before)
	}
}

func TestWaitForExitTimesOut(t *testing.T) {
	before := runtime.NumGoroutine()
	release := make(chan struct{})
	go func() { <-release }()

	if WaitForExit(before, 50*time.Millisecond) {
		t.Error("WaitForExit = true while a goroutine is still blocked")
	}

	close(release)
	if !WaitForExit(before, time.Second) {
		t.Error("WaitForExit = false after the blocked goroutine was released")
	}
}
