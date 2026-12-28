//go:build !solution

package exercise

import "context"

// IsDone reports whether ctx is already done, without waiting. It returns true
// if ctx was cancelled or its deadline has passed.
func IsDone(ctx context.Context) bool {
	// TODO: implement
	return false
}
