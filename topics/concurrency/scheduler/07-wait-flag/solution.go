//go:build solution

package exercise

import (
	"runtime"
	"sync/atomic"
)

// WaitFlag returns only after flag is true. It checks the flag in a loop and
// yields the processor between checks, so the goroutine that sets the flag can
// run even when there is only one P.
func WaitFlag(flag *atomic.Bool) {
	for !flag.Load() {
		runtime.Gosched()
	}
}
