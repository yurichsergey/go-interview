package exercise

import (
	"testing"
	"time"
)

func TestSendBeforeBufferedRoom(t *testing.T) {
	ch := make(chan int, 1)
	if !SendBefore(ch, 4, time.Second) {
		t.Fatal("SendBefore into a buffer with room = false, want true")
	}
	if v := <-ch; v != 4 {
		t.Errorf("received %d, want 4", v)
	}
}

func TestSendBeforeTimesOut(t *testing.T) {
	ch := make(chan int) // nobody receives
	if SendBefore(ch, 1, 10*time.Millisecond) {
		t.Error("SendBefore with no receiver = true, want false")
	}
}

func TestSendBeforeWithReceiver(t *testing.T) {
	ch := make(chan int)
	got := make(chan int, 1)
	go func() {
		got <- <-ch
	}()
	if !SendBefore(ch, 5, time.Second) {
		t.Fatal("SendBefore with a waiting receiver = false, want true")
	}
	if v := <-got; v != 5 {
		t.Errorf("receiver got %d, want 5", v)
	}
}
