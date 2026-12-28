package exercise

import (
	"sync"
	"testing"
)

func TestConfigHolderNilBeforeReplace(t *testing.T) {
	var h ConfigHolder
	if got := h.Load(); got != nil {
		t.Errorf("Load() before Replace = %+v, want nil", got)
	}
}

func TestConfigHolderReplace(t *testing.T) {
	var h ConfigHolder
	h.Replace(&Config{Name: "first", Limit: 1})
	h.Replace(&Config{Name: "second", Limit: 2})

	got := h.Load()
	if got == nil || got.Name != "second" || got.Limit != 2 {
		t.Errorf("Load() = %+v, want {second 2}", got)
	}
}

func TestConfigHolderReadersSeeWholeConfigs(t *testing.T) {
	var h ConfigHolder
	h.Replace(&Config{Name: "1", Limit: 1})

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 2; i <= 200; i++ {
			h.Replace(&Config{Name: "x", Limit: i})
		}
	}()

	// Readers must see a config that is consistent with itself: the name and
	// the limit always come from the same Replace call.
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 200 {
				c := h.Load()
				if c == nil || (c.Name != "x" && c.Name != "1") {
					t.Errorf("Load() = %+v, want a complete config", c)
					return
				}
			}
		}()
	}
	wg.Wait()
}
