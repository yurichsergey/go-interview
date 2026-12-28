//go:build solution

package exercise

import "context"

// Retry calls f up to `attempts` times (attempts is at least 1) and returns nil
// as soon as f succeeds. If every attempt fails, it returns the error from the
// last attempt. Before each attempt, including the first, Retry checks ctx: if
// ctx is done, it stops and returns ctx.Err().
func Retry(ctx context.Context, attempts int, f func() error) error {
	var err error
	for range attempts {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err = f(); err == nil {
			return nil
		}
	}
	return err
}
