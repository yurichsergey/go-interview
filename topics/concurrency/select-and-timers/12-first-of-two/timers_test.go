package exercise

import (
	"testing"
	"time"
)

func TestFirstOfTwoFromA(t *testing.T) {
	a := make(chan string, 1)
	b := make(chan string) // never sends
	a <- "x"
	if got := FirstOfTwo(a, b); got != "x" {
		t.Errorf("FirstOfTwo() = %q, want \"x\"", got)
	}
}

func TestFirstOfTwoFromB(t *testing.T) {
	a := make(chan string) // never sends
	b := make(chan string, 1)
	b <- "y"
	if got := FirstOfTwo(a, b); got != "y" {
		t.Errorf("FirstOfTwo() = %q, want \"y\"", got)
	}
}

func TestFirstOfTwoWaits(t *testing.T) {
	a := make(chan string)
	b := make(chan string)
	go func() {
		time.Sleep(10 * time.Millisecond)
		b <- "late"
	}()
	if got := FirstOfTwo(a, b); got != "late" {
		t.Errorf("FirstOfTwo() = %q, want \"late\"", got)
	}
}
