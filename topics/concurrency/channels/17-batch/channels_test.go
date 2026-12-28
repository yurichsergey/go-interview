package exercise

import (
	"reflect"
	"testing"
	"time"
)

// drainBatches reads ch until it is closed and returns the batches. If ch is
// not closed within a second, it reports an error and returns what it has.
func drainBatches(t *testing.T, ch <-chan []int) [][]int {
	t.Helper()
	var out [][]int
	timeout := time.After(time.Second)
	for {
		select {
		case b, ok := <-ch:
			if !ok {
				return out
			}
			out = append(out, b)
		case <-timeout:
			t.Errorf("channel was not closed within 1s")
			return out
		}
	}
}

// closedWith returns a closed channel that holds vals.
func closedWith(vals ...int) <-chan int {
	ch := make(chan int, len(vals))
	for _, v := range vals {
		ch <- v
	}
	close(ch)
	return ch
}

func TestBatch(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		size int
		want [][]int
	}{
		{"empty", nil, 2, nil},
		{"uneven last batch", []int{1, 2, 3, 4, 5}, 2, [][]int{{1, 2}, {3, 4}, {5}}},
		{"exact fit", []int{1, 2, 3, 4}, 2, [][]int{{1, 2}, {3, 4}}},
		{"one big batch", []int{1, 2, 3}, 10, [][]int{{1, 2, 3}}},
		{"size one", []int{7, 8}, 1, [][]int{{7}, {8}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := drainBatches(t, Batch(closedWith(tt.in...), tt.size))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Batch(%v, %d) sent %v, want %v", tt.in, tt.size, got, tt.want)
			}
		})
	}
}
