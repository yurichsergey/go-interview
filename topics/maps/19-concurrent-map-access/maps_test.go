package exercise

import (
	"reflect"
	"sync"
	"testing"
)

func TestSafeCounterConcurrent(t *testing.T) {
	var c SafeCounter

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				c.Inc("/home")
				c.Inc("/about")
			}
		}()
	}
	wg.Wait()

	if got := c.Get("/home"); got != 5000 {
		t.Errorf(`Get("/home") = %d, want 5000`, got)
	}
	if got := c.Get("/about"); got != 5000 {
		t.Errorf(`Get("/about") = %d, want 5000`, got)
	}
	if got := c.Get("/missing"); got != 0 {
		t.Errorf(`Get("/missing") = %d, want 0`, got)
	}
}

func TestSafeCounterSnapshot(t *testing.T) {
	var c SafeCounter

	if got := c.Snapshot(); got == nil || len(got) != 0 {
		t.Errorf("Snapshot of an empty counter = %v, want an empty non-nil map", got)
	}

	c.Inc("a")
	snap := c.Snapshot()
	snap["a"] = 100

	if want := map[string]int{"a": 1}; !reflect.DeepEqual(c.Snapshot(), want) {
		t.Errorf("Snapshot = %v, want %v; changing a snapshot must not change the counter", c.Snapshot(), want)
	}
}
