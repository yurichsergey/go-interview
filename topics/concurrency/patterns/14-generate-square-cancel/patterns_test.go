package exercise

import (
	"slices"
	"testing"
	"time"
)

func TestGenerateAll(t *testing.T) {
	done := make(chan struct{})
	defer close(done)
	var got []int
	for v := range Generate(done, 4) {
		got = append(got, v)
	}
	if !slices.Equal(got, []int{0, 1, 2, 3}) {
		t.Errorf("Generate(4) = %v, want [0 1 2 3]", got)
	}
}

func TestGenerateStopsOnDone(t *testing.T) {
	done := make(chan struct{})
	out := Generate(done, 1000)
	<-out
	<-out
	close(done)

	// After done is closed, the output must close soon, and not keep sending.
	timeout := time.After(2 * time.Second)
	for {
		select {
		case _, ok := <-out:
			if !ok {
				return
			}
		case <-timeout:
			t.Fatal("Generate did not close its output after done was closed")
		}
	}
}

func TestSquare(t *testing.T) {
	done := make(chan struct{})
	defer close(done)
	in := make(chan int)
	go func() {
		defer close(in)
		for _, n := range []int{2, 3, 4} {
			in <- n
		}
	}()
	var got []int
	for v := range Square(done, in) {
		got = append(got, v)
	}
	if !slices.Equal(got, []int{4, 9, 16}) {
		t.Errorf("Square() = %v, want [4 9 16]", got)
	}
}
