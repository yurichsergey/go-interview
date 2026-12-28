package exercise

import "testing"

func TestRunRounds(t *testing.T) {
	const rounds, workers = 4, 3

	// Each call logs its round. The buffer fits every call, so no call blocks.
	log := make(chan int, rounds*workers)
	RunRounds(rounds, workers, func(round, worker int) {
		log <- round
	})
	close(log)

	var seen []int
	for round := range log {
		seen = append(seen, round)
	}

	if len(seen) != rounds*workers {
		t.Fatalf("%d calls were logged, want %d", len(seen), rounds*workers)
	}
	// A round must finish before the next starts, so the logged rounds never
	// go down: 0, 0, 0, 1, 1, 1, ...
	for i := 1; i < len(seen); i++ {
		if seen[i] < seen[i-1] {
			t.Fatalf("round %d started before round %d finished: %v", seen[i], seen[i-1], seen)
		}
	}
	counts := make(map[int]int)
	for _, r := range seen {
		counts[r]++
	}
	for r := range rounds {
		if counts[r] != workers {
			t.Errorf("round %d had %d calls, want %d", r, counts[r], workers)
		}
	}
}
