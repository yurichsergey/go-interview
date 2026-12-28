//go:build solution

package exercise

import (
	"context"
	"errors"
)

// WithCancelReason returns a child of parent and a cancel function. Calling the
// cancel function cancels the child with the reason as its cause: after that,
// context.Cause(ctx) returns an error whose message is reason. Only the first
// call has an effect, as with context.WithCancelCause.
func WithCancelReason(parent context.Context) (context.Context, func(reason string)) {
	ctx, cancel := context.WithCancelCause(parent)
	return ctx, func(reason string) {
		cancel(errors.New(reason))
	}
}
