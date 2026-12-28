package exercise

import "testing"

func TestQueueFIFO(t *testing.T) {
	var q Queue[string]
	q.Enqueue("a")
	q.Enqueue("b")
	q.Enqueue("c")
	if got := q.Len(); got != 3 {
		t.Errorf("Len() = %d, want 3", got)
	}
	for _, want := range []string{"a", "b", "c"} {
		v, ok := q.Dequeue()
		if !ok || v != want {
			t.Fatalf("Dequeue() = %q, %v; want %q, true", v, ok, want)
		}
	}
}

func TestQueueDequeueEmpty(t *testing.T) {
	var q Queue[int]
	v, ok := q.Dequeue()
	if ok || v != 0 {
		t.Errorf("Dequeue() on empty queue = %d, %v; want 0, false", v, ok)
	}
}

func TestQueueInterleaved(t *testing.T) {
	var q Queue[int]
	q.Enqueue(1)
	q.Enqueue(2)
	if v, _ := q.Dequeue(); v != 1 {
		t.Errorf("Dequeue() = %d, want 1", v)
	}
	q.Enqueue(3)
	if v, _ := q.Dequeue(); v != 2 {
		t.Errorf("Dequeue() = %d, want 2", v)
	}
	if v, _ := q.Dequeue(); v != 3 {
		t.Errorf("Dequeue() = %d, want 3", v)
	}
	if got := q.Len(); got != 0 {
		t.Errorf("Len() after draining = %d, want 0", got)
	}
}
