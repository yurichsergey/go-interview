package exercise

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestCacheSetGetDelete(t *testing.T) {
	c := NewCache()

	if _, ok := c.Get("a"); ok {
		t.Error("Get on an empty cache: ok = true, want false")
	}

	c.Set("a", "1")
	if v, ok := c.Get("a"); !ok || v != "1" {
		t.Errorf(`Get("a") = (%q, %v), want ("1", true)`, v, ok)
	}

	c.Set("a", "2")
	if v, _ := c.Get("a"); v != "2" {
		t.Errorf(`after overwrite, Get("a") = %q, want "2"`, v)
	}

	c.Delete("a")
	c.Delete("missing") // must not panic
	if _, ok := c.Get("a"); ok {
		t.Error("Get after Delete: ok = true, want false")
	}
}

func TestCacheGetOrCompute(t *testing.T) {
	c := NewCache()
	c.Set("x", "keep")

	got := c.GetOrCompute("x", func() string { return "new" })
	if got != "keep" {
		t.Errorf(`GetOrCompute("x") = %q, want "keep" (existing value)`, got)
	}
	if got := c.GetOrCompute("y", func() string { return "new" }); got != "new" {
		t.Errorf(`GetOrCompute("y") = %q, want "new"`, got)
	}
}

func TestCacheGetOrComputeRunsOncePerKey(t *testing.T) {
	c := NewCache()

	var calls int32
	compute := func() string {
		atomic.AddInt32(&calls, 1)
		return "computed"
	}

	const workers = 20
	results := make([]string, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = c.GetOrCompute("k", compute)
		}(i)
	}
	wg.Wait()

	if n := atomic.LoadInt32(&calls); n != 1 {
		t.Errorf("compute ran %d times, want 1", n)
	}
	for i, r := range results {
		if r != "computed" {
			t.Errorf("goroutine %d got %q, want %q", i, r, "computed")
		}
	}
}
