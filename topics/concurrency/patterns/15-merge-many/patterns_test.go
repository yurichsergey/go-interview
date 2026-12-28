package exercise

import (
	"slices"
	"testing"
	"time"
)

// feed returns a channel that sends the values and then closes.
func feed(vals ...int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for _, v := range vals {
			ch <- v
		}
	}()
	return ch
}

func TestMergeMany(t *testing.T) {
	out := Merge(feed(1, 2), feed(3), feed(4, 5, 6))
	var got []int
	timeout := time.After(2 * time.Second)
	for {
		select {
		case v, ok := <-out:
			if !ok {
				slices.Sort(got)
				if !slices.Equal(got, []int{1, 2, 3, 4, 5, 6}) {
					t.Errorf("Merge() values = %v, want [1 2 3 4 5 6]", got)
				}
				return
			}
			got = append(got, v)
		case <-timeout:
			t.Fatal("Merge did not close its output after all inputs closed")
		}
	}
}

func TestMergeNoInputs(t *testing.T) {
	if _, ok := <-Merge(); ok {
		t.Error("Merge() with no inputs produced a value")
	}
}
