//go:build !solution

package exercise

import "context"

// Retry calls f up to `attempts` times (attempts is at least 1) and returns nil
// as soon as f succeeds. If every attempt fails, it returns the error from the
// last attempt. Before each attempt, including the first, Retry checks ctx: if
// ctx is done, it stops and returns ctx.Err().
func Retry(ctx context.Context, attempts int, f func() error) error {
	// TODO: implement
	return nil
}
