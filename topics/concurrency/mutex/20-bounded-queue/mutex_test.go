package exercise

import (
	"sync"
	"testing"
	"time"
)

func TestQueueIsFirstInFirstOut(t *testing.T) {
	q := NewQueue(3)
	q.Put(1)
	q.Put(2)
	q.Put(3)
	for _, want := range []int{1, 2, 3} {
		if got := q.Get(); got != want {
			t.Errorf("Get() = %d, want %d", got, want)
		}
	}
}

func TestQueuePutBlocksWhenFull(t *testing.T) {
	q := NewQueue(1)
	q.Put(1)

	done := make(chan struct{})
	go func() {
		q.Put(2)
		close(done)
	}()

	select {
	case <-done:
		t.Fatal("Put on a full queue returned without waiting")
	case <-time.After(50 * time.Millisecond):
	}

	if got := q.Get(); got != 1 {
		t.Errorf("Get() = %d, want 1", got)
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("blocked Put did not finish after Get made room")
	}
	if got := q.Get(); got != 2 {
		t.Errorf("Get() = %d, want 2", got)
	}
}

func TestQueueGetBlocksWhenEmpty(t *testing.T) {
	q := NewQueue(2)

	got := make(chan int)
	go func() {
		got <- q.Get()
	}()

	select {
	case v := <-got:
		t.Fatalf("Get on an empty queue returned %d without waiting", v)
	case <-time.After(50 * time.Millisecond):
	}

	q.Put(42)
	select {
	case v := <-got:
		if v != 42 {
			t.Errorf("Get() = %d, want 42", v)
		}
	case <-time.After(time.Second):
		t.Fatal("blocked Get did not finish after Put added a value")
	}
}

func TestQueueProducerConsumer(t *testing.T) {
	const n = 500
	q := NewQueue(4)

	go func() {
		for i := 1; i <= n; i++ {
			q.Put(i)
		}
	}()

	sum := 0
	last := 0
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range n {
			v := q.Get()
			if v != last+1 {
				t.Errorf("Get() = %d after %d, want %d: order not kept", v, last, last+1)
				return
			}
			last = v
			sum += v
		}
	}()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("producer and consumer did not finish within 5s")
	}
	if want := n * (n + 1) / 2; sum != want {
		t.Errorf("sum of values = %d, want %d", sum, want)
	}
}
