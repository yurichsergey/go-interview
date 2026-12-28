package exercise

import (
	"sync/atomic"
	"testing"
)

func TestForEachChunkCallsEachItemOnce(t *testing.T) {
	items := make([]int, 1000)
	for i := range items {
		items[i] = i
	}
	seen := make([]atomic.Int32, len(items))
	ForEachChunk(items, func(v int) {
		seen[v].Add(1)
	})
	for i := range seen {
		if n := seen[i].Load(); n != 1 {
			t.Fatalf("item %d was processed %d times, want 1", i, n)
		}
	}
}

func TestForEachChunkOneItem(t *testing.T) {
	var calls atomic.Int32
	ForEachChunk([]int{7}, func(v int) {
		if v != 7 {
			t.Errorf("f(%d), want f(7)", v)
		}
		calls.Add(1)
	})
	if n := calls.Load(); n != 1 {
		t.Errorf("f was called %d times, want 1", n)
	}
}

func TestForEachChunkEmpty(t *testing.T) {
	ForEachChunk(nil, func(int) {
		t.Error("f was called for empty input")
	})
}
