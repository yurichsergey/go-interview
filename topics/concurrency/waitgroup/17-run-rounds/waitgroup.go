//go:build !solution

package exercise

// RunRounds runs `rounds` rounds of work. In each round, `workers` goroutines
// call work(round, worker) at the same time. A round must finish completely
// before the next one starts. Use a single sync.WaitGroup for all the rounds.
// RunRounds returns after the last round has finished.
func RunRounds(rounds, workers int, work func(round, worker int)) {
	// TODO: implement
}
