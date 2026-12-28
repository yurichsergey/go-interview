//go:build solution

package exercise

import (
	"runtime"
	"sync"
)

// ForEachChunk calls f once for every item. It splits items into at most
// runtime.GOMAXPROCS(0) chunks and runs each chunk in its own goroutine. It
// returns after every call to f has finished. f may run on several goroutines
// at once. If items is empty, it does nothing.
func ForEachChunk(items []int, f func(int)) {
	if len(items) == 0 {
		return
	}
	workers := min(runtime.GOMAXPROCS(0), len(items))
	chunk := (len(items) + workers - 1) / workers

	var wg sync.WaitGroup
	for start := 0; start < len(items); start += chunk {
		end := min(start+chunk, len(items))
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, item := range items[start:end] {
				f(item)
			}
		}()
	}
	wg.Wait()
}
