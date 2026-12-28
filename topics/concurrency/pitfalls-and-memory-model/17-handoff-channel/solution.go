//go:build solution

package exercise

// Handoff computes in*2 in a separate goroutine, and passes the result back on a
// channel. It returns the result. Use the channel to order the work: no mutex is
// needed, because the send happens before the receive completes.
func Handoff(in int) int {
	done := make(chan int)
	go func() {
		done <- in * 2
	}()
	return <-done
}
