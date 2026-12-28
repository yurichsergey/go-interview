//go:build solution

package exercise

import "runtime"

// RunWithProcs sets GOMAXPROCS to n, calls f, and then restores the previous
// value. The value is restored even if f panics, and the panic is not
// recovered. n is at least 1.
func RunWithProcs(n int, f func()) {
	prev := runtime.GOMAXPROCS(n)
	defer runtime.GOMAXPROCS(prev)
	f()
}
