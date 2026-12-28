package exercise

import (
	"errors"
	"testing"
)

func TestNewUserTrimsSpaces(t *testing.T) {
	u, err := NewUser("  Ann ", " ann@example.com ")
	if err != nil || u == nil {
		t.Fatalf("NewUser() = %v, %v; want a user and nil error", u, err)
	}
	if u.Name != "Ann" || u.Email != "ann@example.com" {
		t.Errorf("NewUser() = %+v; want Name Ann and Email ann@example.com", *u)
	}
}

func TestNewUserRejectsBadInput(t *testing.T) {
	tests := []struct {
		name  string
		email string
		want  error
	}{
		{"", "a@b.c", ErrEmptyName},
		{"   ", "a@b.c", ErrEmptyName},
		{"Ann", "annexample.com", ErrBadEmail},
		{"Ann", "@example.com", ErrBadEmail},
		{"Ann", "ann@", ErrBadEmail},
		{"Ann", "", ErrBadEmail},
	}
	for _, tt := range tests {
		u, err := NewUser(tt.name, tt.email)
		if !errors.Is(err, tt.want) {
			t.Errorf("NewUser(%q, %q) error = %v, want %v", tt.name, tt.email, err, tt.want)
		}
		if err != nil && u != nil {
			t.Errorf("NewUser(%q, %q) returned a user with an error", tt.name, tt.email)
		}
	}
}
