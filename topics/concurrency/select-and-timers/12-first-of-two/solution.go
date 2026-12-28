//go:build solution

package exercise

// FirstOfTwo returns the first string received from a or b, whichever arrives first.
func FirstOfTwo(a, b <-chan string) string {
	select {
	case s := <-a:
		return s
	case s := <-b:
		return s
	}
}
