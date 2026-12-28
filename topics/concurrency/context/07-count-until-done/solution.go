//go:build solution

package exercise

import "context"

// CountUntilDone reads values from in and counts them. It stops when in is
// closed, or when ctx is done, and returns the number of values it read.
func CountUntilDone(ctx context.Context, in <-chan int) int {
	n := 0
	for {
		select {
		case <-ctx.Done():
			return n
		case _, ok := <-in:
			if !ok {
				return n
			}
			n++
		}
	}
}
