//go:build solution

package exercise

import "context"

// Producer sends values in order to the returned channel, then closes it. If
// ctx is done first, Producer stops sending and closes the channel at once.
// Each send must also watch ctx, so the goroutine never stays blocked on a
// reader that has gone away.
func Producer(ctx context.Context, values ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, v := range values {
			select {
			case out <- v:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}
