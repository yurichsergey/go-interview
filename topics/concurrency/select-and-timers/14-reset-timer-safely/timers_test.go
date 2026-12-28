package exercise

import (
	"testing"
	"time"
)

func TestResetTimerDropsStaleValue(t *testing.T) {
	timer := time.NewTimer(time.Millisecond)
	time.Sleep(10 * time.Millisecond) // the timer has fired, and its value is waiting

	ResetTimer(timer, time.Hour)

	select {
	case <-timer.C:
		t.Fatal("the stale value fired the reset timer early")
	case <-time.After(20 * time.Millisecond):
	}
}

func TestResetTimerFiresAfterReset(t *testing.T) {
	timer := time.NewTimer(time.Hour)
	ResetTimer(timer, time.Millisecond)

	select {
	case <-timer.C:
	case <-time.After(2 * time.Second):
		t.Fatal("timer did not fire after ResetTimer")
	}
}
