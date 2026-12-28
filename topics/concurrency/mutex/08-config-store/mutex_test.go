package exercise

import (
	"fmt"
	"sync"
	"testing"
)

func TestConfigStoreGetAndSet(t *testing.T) {
	s := NewConfigStore()
	if _, ok := s.Get("missing"); ok {
		t.Error("Get on an empty store reported the key as set")
	}

	s.Set("mode", "fast")
	s.Set("mode", "safe")
	if got, ok := s.Get("mode"); !ok || got != "safe" {
		t.Errorf("Get(mode) = %q, %v; want \"safe\", true", got, ok)
	}
}

func TestConfigStoreSnapshotIsACopy(t *testing.T) {
	s := NewConfigStore()
	s.Set("a", "1")

	snap := s.Snapshot()
	if len(snap) != 1 || snap["a"] != "1" {
		t.Fatalf("Snapshot() = %v, want map[a:1]", snap)
	}

	snap["a"] = "changed"
	snap["b"] = "new"
	if got, _ := s.Get("a"); got != "1" {
		t.Errorf("after changing the snapshot, Get(a) = %q, want 1", got)
	}
	if _, ok := s.Get("b"); ok {
		t.Error("after changing the snapshot, the store has key b")
	}
}

func TestConfigStoreConcurrentReadersAndWriter(t *testing.T) {
	s := NewConfigStore()
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range 200 {
			s.Set(fmt.Sprint("key", i%10), fmt.Sprint(i))
		}
	}()
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 200 {
				s.Get("key1")
				s.Snapshot()
			}
		}()
	}
	wg.Wait()

	if got := len(s.Snapshot()); got != 10 {
		t.Errorf("final store has %d keys, want 10", got)
	}
}
