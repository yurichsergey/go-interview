package exercise

import "testing"

func TestLRUCache(t *testing.T) {
	c := NewLRUCache(2)
	c.Put(1, 1)
	c.Put(2, 2)

	if v, ok := c.Get(1); !ok || v != 1 {
		t.Fatalf("Get(1) = (%d, %v), want (1, true)", v, ok)
	}

	c.Put(3, 3) // evicts 2, the least recently used key
	if _, ok := c.Get(2); ok {
		t.Error("Get(2) found, want it evicted")
	}
	if v, ok := c.Get(3); !ok || v != 3 {
		t.Errorf("Get(3) = (%d, %v), want (3, true)", v, ok)
	}

	c.Put(1, 10) // update an existing key, which makes it most recently used
	c.Put(4, 4)  // evicts 3

	if v, ok := c.Get(1); !ok || v != 10 {
		t.Errorf("Get(1) = (%d, %v), want (10, true)", v, ok)
	}
	if _, ok := c.Get(3); ok {
		t.Error("Get(3) found, want it evicted")
	}
	if v, ok := c.Get(4); !ok || v != 4 {
		t.Errorf("Get(4) = (%d, %v), want (4, true)", v, ok)
	}
}

func TestLRUCacheZeroCapacity(t *testing.T) {
	c := NewLRUCache(0)
	c.Put(1, 1)
	if _, ok := c.Get(1); ok {
		t.Error("Get on a zero-capacity cache: ok = true, want false")
	}
}
