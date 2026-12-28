//go:build !solution

package exercise

// WorkerPool applies f to every job, using workers goroutines at the same time. The
// result for jobs[i] is at index i of the returned slice, so the order of the
// results matches the order of the jobs. A workers value of 0 or less is treated as 1.
func WorkerPool(jobs []int, workers int, f func(int) int) []int {
	// TODO: implement
	return nil
}
