package exercise

import (
	"sync"
	"testing"
)

func TestBufferPoolGetReturnsEmptyBuffer(t *testing.T) {
	p := NewBufferPool()
	b := p.Get()
	if b == nil {
		t.Fatal("Get() = nil, want a buffer")
	}
	if b.Len() != 0 {
		t.Errorf("new buffer has %d bytes, want 0", b.Len())
	}
}

func TestBufferPoolPutEmptiesBuffer(t *testing.T) {
	p := NewBufferPool()
	b := p.Get()
	if b == nil {
		t.Fatal("Get() = nil, want a buffer")
	}
	b.WriteString("old data")
	p.Put(b)

	// The pool may hand back the same buffer or a new one. Either way it must
	// be empty.
	again := p.Get()
	if again == nil {
		t.Fatal("Get() after Put = nil, want a buffer")
	}
	if again.Len() != 0 {
		t.Errorf("buffer from the pool has %q, want it empty", again.String())
	}
}

func TestBufferPoolConcurrentUse(t *testing.T) {
	p := NewBufferPool()
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 200 {
				b := p.Get()
				if b == nil {
					t.Error("Get() = nil, want a buffer")
					return
				}
				if b.Len() != 0 {
					t.Errorf("buffer from the pool has %d bytes, want 0", b.Len())
				}
				b.WriteString("message")
				if b.String() != "message" {
					t.Errorf("buffer holds %q, want %q", b.String(), "message")
				}
				p.Put(b)
			}
		}()
	}
	wg.Wait()
}
