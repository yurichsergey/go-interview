//go:build solution

package exercise

import "sync"

// RunRounds runs `rounds` rounds of work. In each round, `workers` goroutines
// call work(round, worker) at the same time. A round must finish completely
// before the next one starts. Use a single sync.WaitGroup for all the rounds.
// RunRounds returns after the last round has finished.
func RunRounds(rounds, workers int, work func(round, worker int)) {
	var wg sync.WaitGroup
	for round := range rounds {
		for worker := range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				work(round, worker)
			}()
		}
		// The counter is zero again after Wait, so the WaitGroup can be reused
		// for the next round.
		wg.Wait()
	}
}
