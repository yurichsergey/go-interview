package exercise

import "testing"

func TestTrySendWithRoom(t *testing.T) {
	ch := make(chan int, 1)
	if !TrySend(ch, 3) {
		t.Fatal("TrySend into an empty buffer = false, want true")
	}
	if v := <-ch; v != 3 {
		t.Errorf("received %d, want 3", v)
	}
}

func TestTrySendFull(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 1
	if TrySend(ch, 2) {
		t.Error("TrySend into a full buffer = true, want false")
	}
	if v := <-ch; v != 1 {
		t.Errorf("the value already in the buffer changed to %d, want 1", v)
	}
}

func TestTrySendNilChannel(t *testing.T) {
	var ch chan int
	if TrySend(ch, 1) {
		t.Error("TrySend on a nil channel = true, want false")
	}
}
