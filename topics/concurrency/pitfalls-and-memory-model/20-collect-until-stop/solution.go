//go:build solution

package exercise

// Collect reads values from in and returns them, until either in is closed or stop is
// closed, whichever comes first. The values read before that point are returned, in
// order. If stop is already closed, it returns an empty result without waiting.
func Collect(in <-chan int, stop <-chan struct{}) []int {
	var out []int
	for {
		select {
		case <-stop:
			return out
		case v, ok := <-in:
			if !ok {
				return out
			}
			out = append(out, v)
		}
	}
}
