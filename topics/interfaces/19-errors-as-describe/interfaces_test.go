package exercise

import (
	"errors"
	"fmt"
	"testing"
)

func TestDescribe(t *testing.T) {
	notFound := &NotFoundError{Resource: "user"}

	tests := []struct {
		name string
		err  error
		want string
	}{
		{"nil", nil, "nil"},
		{"not found", notFound, "missing user"},
		{"wrapped once", fmt.Errorf("load profile: %w", notFound), "missing user"},
		{"wrapped twice", fmt.Errorf("handler: %w", fmt.Errorf("load: %w", notFound)), "missing user"},
		{"other error", errors.New("boom"), "other: boom"},
		{"other wrapped", fmt.Errorf("save: %w", errors.New("boom")), "other: save: boom"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Describe(tt.err); got != tt.want {
				t.Errorf("Describe() = %q, want %q", got, tt.want)
			}
		})
	}
}
