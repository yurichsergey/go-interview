package exercise

import (
	"context"
	"testing"
)

func TestUserFromEmpty(t *testing.T) {
	if name, ok := UserFrom(context.Background()); ok || name != "" {
		t.Errorf("UserFrom(Background) = %q, %v; want \"\", false", name, ok)
	}
}

func TestWithUserRoundTrip(t *testing.T) {
	ctx := WithUser(context.Background(), "ann")
	if name, ok := UserFrom(ctx); !ok || name != "ann" {
		t.Errorf("UserFrom() = %q, %v; want \"ann\", true", name, ok)
	}

	// The value is inherited by a child context.
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	if name, ok := UserFrom(child); !ok || name != "ann" {
		t.Errorf("UserFrom(child) = %q, %v; want \"ann\", true", name, ok)
	}
}

func TestWithUserPlainStringKeyIsNotUser(t *testing.T) {
	ctx := WithUser(context.Background(), "ann")
	// A plain string key must not find the user, because it has another type.
	if got := ctx.Value("user"); got != nil {
		t.Errorf("ctx.Value(\"user\") = %v, want nil", got)
	}
}
