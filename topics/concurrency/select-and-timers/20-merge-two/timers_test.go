package exercise

import (
	"slices"
	"testing"
	"time"
)

func TestMergeAllValues(t *testing.T) {
	a := make(chan int)
	b := make(chan int)
	go func() {
		a <- 1
		a <- 2
		close(a)
	}()
	go func() {
		b <- 3
		close(b)
	}()

	out := Merge(a, b)
	var got []int
	timeout := time.After(2 * time.Second)
	for {
		select {
		case v, ok := <-out:
			if !ok {
				slices.Sort(got)
				if !slices.Equal(got, []int{1, 2, 3}) {
					t.Errorf("Merge() values = %v, want [1 2 3]", got)
				}
				return
			}
			got = append(got, v)
		case <-timeout:
			t.Fatal("Merge did not close its output after both inputs closed")
		}
	}
}

func TestMergeEmptyInputs(t *testing.T) {
	a := make(chan int)
	b := make(chan int)
	close(a)
	close(b)
	if _, ok := <-Merge(a, b); ok {
		t.Error("Merge of two closed empty channels produced a value")
	}
}
