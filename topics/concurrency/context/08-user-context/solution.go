//go:build solution

package exercise

import "context"

// userKey is an unexported type, so no other package can create a value with
// the same key type.
type userKey struct{}

// WithUser returns a copy of ctx that carries the user name. Use an unexported
// key type for the key, so that no other package can build the same key.
func WithUser(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, userKey{}, name)
}

// UserFrom returns the user name stored in ctx, and whether one was found.
func UserFrom(ctx context.Context) (string, bool) {
	name, ok := ctx.Value(userKey{}).(string)
	return name, ok
}
