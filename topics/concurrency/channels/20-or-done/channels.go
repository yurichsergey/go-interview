//go:build !solution

package exercise

// OrDone forwards values from in to the returned channel. It stops when in is
// closed or when done is closed, and then it closes the returned channel.
// Forwarding must not block forever: if done is closed while a value is
// waiting to be sent, the value is dropped and the goroutine exits.
func OrDone(done <-chan struct{}, in <-chan int) <-chan int {
	// TODO: implement
	return nil
}
