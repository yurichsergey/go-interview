//go:build solution

package exercise

// Batch reads values from in and sends them in slices of up to size values.
// Every batch has exactly size values, except the last one, which holds the
// rest and may be shorter. When in is closed, Batch sends any values left
// over and closes the output. size is at least 1.
//
// Example: values 1..5 with size 2 are sent as [1 2], [3 4], [5].
func Batch(in <-chan int, size int) <-chan []int {
	out := make(chan []int)
	go func() {
		defer close(out)
		var batch []int
		for v := range in {
			batch = append(batch, v)
			if len(batch) == size {
				out <- batch
				batch = nil // start a new slice; the sent one must not change
			}
		}
		if len(batch) > 0 {
			out <- batch
		}
	}()
	return out
}
