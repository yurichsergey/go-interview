//go:build solution

package exercise

import (
	"strings"
	"sync"
)

// CountWords counts the words in texts and returns a map from each word to how
// many times it appears. Words are separated by white space (strings.Fields),
// and the counting is case-sensitive. The texts are split among `workers`
// goroutines (at least 1). Each goroutine counts into its own map, and the
// maps are merged after every goroutine has finished, so no map is written by
// two goroutines at once. For no texts it returns an empty, non-nil map.
func CountWords(texts []string, workers int) map[string]int {
	chunk := (len(texts) + workers - 1) / workers
	partial := make([]map[string]int, workers)

	var wg sync.WaitGroup
	for w := range workers {
		partial[w] = make(map[string]int)
		start := min(w*chunk, len(texts))
		end := min(start+chunk, len(texts))
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, text := range texts[start:end] {
				for _, word := range strings.Fields(text) {
					partial[w][word]++
				}
			}
		}()
	}
	wg.Wait()

	total := make(map[string]int)
	for _, counts := range partial {
		for word, n := range counts {
			total[word] += n
		}
	}
	return total
}
