//go:build solution

package exercise

// Tee copies a channel into two. Every value from in is sent to both returned
// channels, in order. Both returned channels are closed when in is closed.
//
// Each value must be sent to both outputs before the next value is read, so
// the two readers should read at the same time. A reader that stops reading
// blocks the whole tee.
func Tee(in <-chan int) (<-chan int, <-chan int) {
	a := make(chan int)
	b := make(chan int)
	go func() {
		defer close(a)
		defer close(b)
		for v := range in {
			a <- v
			b <- v
		}
	}()
	return a, b
}
