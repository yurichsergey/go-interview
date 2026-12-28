//go:build solution

package exercise

import "time"

// RunTicks calls f(0), f(1), ..., f(n-1), one call per tick of a ticker with interval
// d. It stops the ticker before it returns. For n of 0 or less it returns without
// calling f.
func RunTicks(d time.Duration, n int, f func(int)) {
	if n <= 0 {
		return
	}
	t := time.NewTicker(d)
	defer t.Stop()
	for i := range n {
		<-t.C
		f(i)
	}
}
