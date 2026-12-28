//go:build !solution

package exercise

import "context"

// WithUser returns a copy of ctx that carries the user name. Use an unexported
// key type for the key, so that no other package can build the same key.
func WithUser(ctx context.Context, name string) context.Context {
	// TODO: implement
	return ctx
}

// UserFrom returns the user name stored in ctx, and whether one was found.
func UserFrom(ctx context.Context) (string, bool) {
	// TODO: implement
	return "", false
}
