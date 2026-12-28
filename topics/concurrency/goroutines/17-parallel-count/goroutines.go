//go:build !solution

package exercise

// ParallelCount returns how many words satisfy pred. It splits words into
// `workers` chunks (workers is at least 1), counts the matches in each chunk
// in its own goroutine, and adds the counts together. For no words it
// returns 0.
func ParallelCount(words []string, pred func(string) bool, workers int) int {
	// TODO: implement
	return 0
}
