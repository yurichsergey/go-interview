//go:build solution

package exercise

import "time"

// SendBefore tries to send v on ch for up to d. It returns true if the value was
// sent, and false if the send had not happened by the deadline.
func SendBefore(ch chan<- int, v int, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case ch <- v:
		return true
	case <-timer.C:
		return false
	}
}
