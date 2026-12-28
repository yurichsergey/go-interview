//go:build !solution

package exercise

import (
	"sync"
	"time"
)

// WaitTimeout waits for wg to reach zero, for at most d. It returns true if
// the WaitGroup finished in time, and false if the timeout expired first.
//
// WaitGroup.Wait cannot be cancelled, so after a timeout the waiting goroutine
// stays until the counter does reach zero. Do not start a new call that waits
// on the same WaitGroup forever.
func WaitTimeout(wg *sync.WaitGroup, d time.Duration) bool {
	// TODO: implement
	return false
}
