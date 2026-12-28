//go:build solution

package exercise

import "sync"

// ParallelCount returns how many words satisfy pred. It splits words into
// `workers` chunks (workers is at least 1), counts the matches in each chunk
// in its own goroutine, and adds the counts together. For no words it
// returns 0.
func ParallelCount(words []string, pred func(string) bool, workers int) int {
	chunk := (len(words) + workers - 1) / workers
	counts := make([]int, workers) // each goroutine writes only its own element

	var wg sync.WaitGroup
	for w := range workers {
		start := min(w*chunk, len(words))
		end := min(start+chunk, len(words))
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, word := range words[start:end] {
				if pred(word) {
					counts[w]++
				}
			}
		}()
	}
	wg.Wait()

	total := 0
	for _, c := range counts {
		total += c
	}
	return total
}
