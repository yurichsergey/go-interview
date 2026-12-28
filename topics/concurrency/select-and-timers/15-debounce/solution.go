//go:build solution

package exercise

import "time"

// Debounce forwards a value from in only after no new value has arrived for the
// duration quiet. Each new value restarts the wait, so a burst of values gives one
// output: the last value of the burst. When in is closed, Debounce forwards the
// value that is still waiting, if any, and then closes its output.
func Debounce(in <-chan int, quiet time.Duration) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		var last int
		pending := false
		var fire <-chan time.Time
		for {
			select {
			case v, ok := <-in:
				if !ok {
					if pending {
						out <- last
					}
					return
				}
				last, pending = v, true
				fire = time.After(quiet)
			case <-fire:
				out <- last
				pending = false
				fire = nil
			}
		}
	}()
	return out
}
