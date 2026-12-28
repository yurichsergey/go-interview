//go:build !solution

package exercise

import "context"

// WorkerPool starts `workers` goroutines that read values from jobs, apply f,
// and send the results to the returned channel. The results may come out in
// any order. The pool stops when jobs is closed, or when ctx is done. Every
// receive and every send must watch ctx, so no worker blocks forever. The
// returned channel is closed after all the workers have exited.
func WorkerPool(ctx context.Context, jobs <-chan int, workers int, f func(int) int) <-chan int {
	// TODO: implement
	return nil
}
