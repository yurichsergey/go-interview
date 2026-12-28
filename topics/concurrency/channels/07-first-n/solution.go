//go:build solution

package exercise

// FirstN reads at most n values from in and returns them in order. It stops
// reading after n values, so the values after them stay in the channel. If
// in is closed first, FirstN returns what it has read. For n <= 0 it returns
// nil and reads nothing.
func FirstN(in <-chan int, n int) []int {
	var out []int
	for len(out) < n {
		v, ok := <-in
		if !ok {
			break
		}
		out = append(out, v)
	}
	return out
}
