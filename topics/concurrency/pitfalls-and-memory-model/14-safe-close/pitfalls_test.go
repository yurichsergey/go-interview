package exercise

import "testing"

func TestSafeCloseOnce(t *testing.T) {
	ch := make(chan int)
	if err := SafeClose(ch); err != nil {
		t.Fatalf("SafeClose() first close = %v, want nil", err)
	}
	select {
	case _, ok := <-ch:
		if ok {
			t.Error("channel delivered a value after SafeClose")
		}
	default:
		t.Error("channel is still open after SafeClose")
	}
}

func TestSafeCloseTwice(t *testing.T) {
	ch := make(chan int)
	SafeClose(ch)
	if err := SafeClose(ch); err == nil {
		t.Error("SafeClose on a closed channel = nil, want an error")
	}
}

func TestSafeCloseNil(t *testing.T) {
	var ch chan int
	if err := SafeClose(ch); err == nil {
		t.Error("SafeClose(nil) = nil, want an error")
	}
}
