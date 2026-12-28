//go:build solution

package exercise

// TrySend sends v on ch if the send can happen right now, and reports whether it did.
// It never blocks. A nil channel can never take a send, so TrySend on it returns false.
func TrySend(ch chan<- int, v int) bool {
	select {
	case ch <- v:
		return true
	default:
		return false
	}
}
